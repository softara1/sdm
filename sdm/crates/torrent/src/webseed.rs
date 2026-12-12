//! Web seeds (BEP 19): a torrent that lists http(s) addresses of its files (`url-list`, as every
//! archive.org item does) can be downloaded from them when the swarm has nobody to give it. librqbit
//! has no web seeds, so SDM fetches the files itself, several connections each, into the place
//! librqbit will write them, then has librqbit check every piece (a piece that doesn't match is
//! downloaded again from peers; nothing unchecked is ever kept as done).

use std::path::{Path, PathBuf};
use std::sync::{Arc, Mutex};
use std::sync::atomic::{AtomicBool, AtomicU64, Ordering};
use std::time::Instant;

/// What a web-seed download has done, read by `Torrents::stats`.
pub struct Web {
    pub total: u64,
    pub done: AtomicU64,
    /// Set to stop the download (the torrent was removed or paused).
    pub cancel: AtomicBool,
    /// Per file of the torrent (same order as `Meta::files`), bytes written.
    pub files: Vec<AtomicU64>,
    last: Mutex<(Instant, u64, f64)>,
}

impl Web {
    pub fn new(total: u64, files: usize) -> Web {
        Web {
            total,
            done: AtomicU64::new(0),
            cancel: AtomicBool::new(false),
            files: (0..files).map(|_| AtomicU64::new(0)).collect(),
            last: Mutex::new((Instant::now(), 0, 0.0)),
        }
    }

    /// Bytes/s, smoothed, from how far it went since this was last asked.
    pub fn speed(&self) -> f64 {
        let now = Instant::now();
        let done = self.done.load(Ordering::Relaxed);
        let mut l = self.last.lock().unwrap_or_else(|e| e.into_inner());
        let dt = now.duration_since(l.0).as_secs_f64();
        if dt >= 0.5 {
            let inst = done.saturating_sub(l.1) as f64 / dt;
            l.2 = if l.2 == 0.0 { inst } else { l.2 * 0.6 + inst * 0.4 };
            *l = (now, done, l.2);
        }
        l.2
    }
}

/// One file to fetch.
pub struct Item {
    /// Its number in the torrent's file list.
    pub index: usize,
    /// Relative to the folder the torrent is saved into.
    pub path: PathBuf,
    pub size: u64,
}

/// The address of a torrent's file at a web seed: a base ending in "/" gets the torrent's name
/// (and, for several files, their path); a base that is the file itself (one-file torrent) is used
/// as it is.
fn address(base: &str, name: &str, multi: bool, path: &Path) -> Option<String> {
    let mut url = url::Url::parse(base).ok()?;
    let with_name = base.ends_with('/') || multi;
    if !with_name {
        return Some(url.into());
    }
    {
        let mut seg = url.path_segments_mut().ok()?;
        seg.pop_if_empty();
        seg.push(name);
        if multi {
            for part in path.components() {
                seg.push(&part.as_os_str().to_string_lossy());
            }
        }
    }
    Some(url.into())
}

/// Download every item from the first web seed that has it. Err: why none could.
pub async fn run(
    client: &reqwest::Client,
    bases: &[String],
    name: &str,
    multi: bool,
    folder: &Path,
    items: &[Item],
    web: &Arc<Web>,
) -> Result<(), String> {
    for item in items {
        let dest = folder.join(&item.path);
        if let Some(dir) = dest.parent() {
            std::fs::create_dir_all(dir).map_err(|e| e.to_string())?;
        }
        let mut last_err = String::from("no web seed");
        let mut ok = false;
        for base in bases {
            let Some(url) = address(base, name, multi, &item.path) else {
                continue;
            };
            // A failed try at one seed starts the file over at the next.
            let back = web.files[item.index].swap(0, Ordering::Relaxed);
            web.done.fetch_sub(back, Ordering::Relaxed);
            match fetch(client, &url, &dest, item, web).await {
                Ok(()) => {
                    ok = true;
                    break;
                }
                Err(e) => last_err = format!("{url}: {e}"),
            }
        }
        if !ok {
            return Err(last_err);
        }
    }
    Ok(())
}

/// A file of at least twice this is fetched in `PARTS` ranges at once.
const PART_MIN: u64 = 16 << 20;
const PARTS: u64 = 4;
const TRIES: u32 = 4;

async fn fetch(
    client: &reqwest::Client,
    url: &str,
    dest: &Path,
    item: &Item,
    web: &Arc<Web>,
) -> Result<(), String> {
    {
        let f = std::fs::OpenOptions::new()
            .write(true)
            .create(true)
            .truncate(false)
            .open(dest)
            .map_err(|e| e.to_string())?;
        if f.metadata().map_err(|e| e.to_string())?.len() != item.size {
            f.set_len(item.size).map_err(|e| e.to_string())?;
        }
    }
    if item.size == 0 {
        return Ok(());
    }
    let parts = if item.size >= PART_MIN * 2 { PARTS } else { 1 };
    let each = item.size.div_ceil(parts);
    let mut tasks = tokio::task::JoinSet::new();
    for p in 0..parts {
        let (from, to) = (p * each, ((p + 1) * each).min(item.size));
        if from >= to {
            continue;
        }
        let (client, url, dest, web) = (client.clone(), url.to_owned(), dest.to_owned(), web.clone());
        let index = item.index;
        tasks.spawn(async move { part(&client, &url, &dest, from, to, index, &web).await });
    }
    let mut result = Ok(());
    while let Some(r) = tasks.join_next().await {
        match r {
            Ok(Ok(())) => {}
            Ok(Err(e)) => {
                result = Err(e);
                tasks.abort_all();
            }
            Err(e) => {
                result = Err(e.to_string());
                tasks.abort_all();
            }
        }
    }
    result
}

/// Bytes `from..to` of the file at `url`, written at the same place in `dest`; a break is
/// resumed where it stopped, a few times.
async fn part(
    client: &reqwest::Client,
    url: &str,
    dest: &Path,
    from: u64,
    to: u64,
    index: usize,
    web: &Web,
) -> Result<(), String> {
    use std::io::{Seek, SeekFrom, Write};
    let mut file = std::fs::OpenOptions::new()
        .write(true)
        .open(dest)
        .map_err(|e| e.to_string())?;
    let mut at = from;
    let mut tries = 0;
    while at < to {
        let res = client
            .get(url)
            .header(reqwest::header::RANGE, format!("bytes={at}-{}", to - 1))
            .send()
            .await;
        let mut resp = match res {
            Ok(r) if r.status() == reqwest::StatusCode::PARTIAL_CONTENT => r,
            Ok(r) => return Err(format!("answered {} to a range request", r.status())),
            Err(e) => {
                tries += 1;
                if tries >= TRIES {
                    return Err(e.to_string());
                }
                tokio::time::sleep(std::time::Duration::from_secs(2)).await;
                continue;
            }
        };
        loop {
            match resp.chunk().await {
                Ok(Some(chunk)) => {
                    if web.cancel.load(Ordering::Relaxed) {
                        return Err("stopped".into());
                    }
                    let room = (to - at) as usize;
                    let data = &chunk[..chunk.len().min(room)];
                    file.seek(SeekFrom::Start(at)).map_err(|e| e.to_string())?;
                    file.write_all(data).map_err(|e| e.to_string())?;
                    at += data.len() as u64;
                    web.done.fetch_add(data.len() as u64, Ordering::Relaxed);
                    web.files[index].fetch_add(data.len() as u64, Ordering::Relaxed);
                    if at >= to {
                        break;
                    }
                }
                Ok(None) => break,
                Err(e) => {
                    tries += 1;
                    if tries >= TRIES {
                        return Err(e.to_string());
                    }
                    break;
                }
            }
        }
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn addresses() {
        let p = PathBuf::from("Softara-Essentials.exe");
        assert_eq!(
            address("https://archive.org/download/", "item", true, &p).unwrap(),
            "https://archive.org/download/item/Softara-Essentials.exe"
        );
        assert_eq!(
            address("http://ia1.us.archive.org/16/items/", "a b", false, &p).unwrap(),
            "http://ia1.us.archive.org/16/items/a%20b"
        );
        assert_eq!(
            address("https://mirror.example/file.iso", "file.iso", false, &PathBuf::from("file.iso")).unwrap(),
            "https://mirror.example/file.iso"
        );
    }
}
