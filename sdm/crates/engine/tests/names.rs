//! The name Download File Info offers (what the look finds), case by case: file types, names with
//! no extension, query-string addresses, Unicode and percent-encoded names, `filename*` against
//! `filename`, tokenized and signed addresses, redirects. A local matrix (always) and real sites
//! (`--ignored`, needs the internet; free, no sign-in). Prints a table; the matrix also asserts.

use std::time::Duration;

use mdm_engine::download::probe;
use mdm_engine::Options;
use mdm_labserver::{Config, LabServer};

fn opts() -> Options {
    Options {
        retry_delay: Duration::from_millis(50),
        max_retries: 1,
        ..Options::default()
    }
}

async fn name_of(url: &str) -> Result<String, String> {
    let url: url::Url = url.parse().map_err(|e| format!("{e}"))?;
    probe(url, Default::default(), &opts())
        .await
        .map(|i| i.file_name)
        .map_err(|e| format!("ERR {e}"))
}

fn enc(s: &str) -> String {
    url::form_urlencoded::byte_serialize(s.as_bytes()).collect()
}

#[tokio::test]
async fn local_matrix() {
    let lab = LabServer::start(Config::default()).await.unwrap();
    let token = "7d4cj7tslftzy2lAxxm3g8n8dp9ssp8Amvqp3tp4hfAtnd20ynl1";
    let g = |p: &str| lab.url(p);
    let redirect = |to: &str| lab.url(&format!("/redirect?to={}", enc(to)));
    let mut cases: Vec<(String, String, String)> = Vec::new(); // (what, url, expected)
    for n in [
        "a.pdf", "a.zip", "setup.exe", "setup.msi", "clip.mp4", "song.mp3", "pic.png", "pic.jpg",
        "letter.docx", "app.apk", "disc.iso", "pack.7z", "src.tar.gz", "sheet.xlsx", "x.webm",
    ] {
        cases.push((format!("plain path {n}"), g(&format!("/gen/1K/{n}")), n.into()));
    }
    cases.push(("no extension in path".into(), g("/gen/1K/README"), "README".into()));
    cases.push((
        "no extension, Content-Disposition names it".into(),
        g(&format!("/gen/1K/{token}?cd=Setup.exe")),
        "Setup.exe".into(),
    ));
    cases.push((
        "query-string address (?seed=5), CD names it".into(),
        g(&format!("/gen/1K/get?seed=5&cd={}", enc("report.pdf"))),
        "report.pdf".into(),
    ));
    cases.push((
        "query-string address (?seed=7), no CD".into(),
        g("/gen/1K/file.php?seed=7"),
        "file.php".into(),
    ));
    cases.push((
        "Arabic name raw in filename=".into(),
        g(&format!("/gen/1K/{token}?cd={}", enc("تقرير السنة.pdf"))),
        "تقرير السنة.pdf".into(),
    ));
    cases.push((
        "Arabic name in filename* (UTF-8''), ASCII fallback".into(),
        g(&format!("/gen/1K/{token}?cdstar={}", enc("تقرير.zip"))),
        "تقرير.zip".into(),
    ));
    cases.push((
        "filename* beats filename".into(),
        g(&format!("/gen/1K/{token}?cdstar={}", enc("real-name.zip"))),
        "real-name.zip".into(),
    ));
    cases.push((
        "percent-encoded path name".into(),
        g("/gen/1K/My%20file%20%281%29.zip"),
        "My file (1).zip".into(),
    ));
    cases.push((
        "percent-encoded Arabic path name".into(),
        g("/gen/1K/%D8%AA%D9%82%D8%B1%D9%8A%D8%B1.pdf"),
        "تقرير.pdf".into(),
    ));
    cases.push((
        "ilovepdf: token path + CD".into(),
        g(&format!("/gen/20K/{token}?cd=DOC-20260907-WA0023-1.pdf")),
        "DOC-20260907-WA0023-1.pdf".into(),
    ));
    cases.push((
        "ilovepdf: redirect to token path + CD".into(),
        redirect(&g(&format!("/gen/20K/{token}?cd=DOC-20260907-WA0023-1.pdf"))),
        "DOC-20260907-WA0023-1.pdf".into(),
    ));
    cases.push((
        "two redirects, then CD".into(),
        redirect(&redirect(&g(&format!("/gen/20K/{token}?cd=two-hops.zip")))),
        "two-hops.zip".into(),
    ));
    cases.push((
        "301 redirect, then CD".into(),
        lab.url(&format!(
            "/redirect?code=301&to={}",
            enc(&g("/gen/1K/blob?cd=moved.iso"))
        )),
        "moved.iso".into(),
    ));
    cases.push((
        "signed CDN link (query signature, CD)".into(),
        g("/gen/1K/9f8e7d6c5b4a?seed=9&expires=1999999999999&cd=signed-file.7z"),
        "signed-file.7z".into(),
    ));
    cases.push((
        "site that only sends CD (path is /download)".into(),
        g("/gen/1K/download?cd=only-in-header.mp4"),
        "only-in-header.mp4".into(),
    ));
    cases.push((
        "inline pdf with filename*".into(),
        g(&format!("/gen/1K/{token}?inline=1&cdstar={}", enc("viewer.pdf"))),
        "viewer.pdf".into(),
    ));
    cases.push((
        "inline, no CD at all (mp3)".into(),
        g("/gen/1K/track.mp3?inline=bare"),
        "track.mp3".into(),
    ));
    cases.push((
        "CD with a path inside".into(),
        g(&format!("/gen/1K/{token}?cd={}", enc("../../evil.exe"))),
        "evil.exe".into(),
    ));
    cases.push((
        "CD with ; inside quotes".into(),
        g(&format!("/gen/1K/{token}?cd={}", enc("a;b.zip"))),
        "a;b.zip".into(),
    ));
    let mut bad = Vec::new();
    println!("\n| case | offered name | expected | result |\n|---|---|---|---|");
    for (what, url, want) in &cases {
        let got = name_of(url).await.unwrap_or_else(|e| e);
        let ok = &got == want;
        println!("| {what} | {got} | {want} | {} |", if ok { "OK" } else { "MISMATCH" });
        if !ok {
            bad.push(what.clone());
        }
    }
    assert!(bad.is_empty(), "wrong names: {bad:?}");
}

#[tokio::test]
#[ignore = "real sites: needs the internet"]
async fn real_sites() {
    let cases = [
        ("GitHub release (302 to a signed asset URL)", "https://github.com/softara1/sdm/releases/download/v1.0.1/SDM-1.0.1-setup.exe", "SDM-1.0.1-setup.exe"),
        ("SourceForge /download (mirror redirect)", "https://sourceforge.net/projects/sevenzip/files/7-Zip/23.01/7z2301-x64.exe/download", "7z2301-x64.exe"),
        ("archive.org /download (redirect to a data node)", "https://archive.org/download/ia-pex/ia-pex_meta.xml", "ia-pex_meta.xml"),
        ("httpbin: only Content-Disposition, quoted with a space", "https://httpbin.org/response-headers?Content-Disposition=attachment%3B%20filename%3D%22report%20final.pdf%22", "report final.pdf"),
        ("httpbin redirect to the GitHub release", "https://httpbin.org/redirect-to?url=https%3A%2F%2Fgithub.com%2Fsoftara1%2Fsdm%2Freleases%2Fdownload%2Fv1.0.1%2FSDM-1.0.1-setup.exe", "SDM-1.0.1-setup.exe"),
        ("7-zip.org (CD without quotes)", "https://www.7-zip.org/a/7z2301-x64.exe", "7z2301-x64.exe"),
        ("Google dl (CD 'attachment' with no name)", "https://dl.google.com/android/repository/commandlinetools-win-9477386_latest.zip", "commandlinetools-win-9477386_latest.zip"),
        ("W3C pdf, no CD", "https://www.w3.org/WAI/ER/tests/xhtml/testfiles/resources/pdf/dummy.pdf", "dummy.pdf"),
        ("Wikimedia image, no CD", "https://upload.wikimedia.org/wikipedia/commons/4/47/PNG_transparency_demonstration_1.png", "PNG_transparency_demonstration_1.png"),
        ("GNU ftp tar.gz", "https://ftp.gnu.org/gnu/hello/hello-2.12.tar.gz", "hello-2.12.tar.gz"),
        ("raw.githubusercontent text", "https://raw.githubusercontent.com/softara1/sdm/main/README.md", "README.md"),
        ("learningcontainer zip", "https://www.learningcontainer.com/wp-content/uploads/2020/05/sample-zip-file.zip", "sample-zip-file.zip"),
    ];
    println!("\n| site | offered name | expected | result |\n|---|---|---|---|");
    for (what, url, want) in cases {
        let got = name_of(url).await.unwrap_or_else(|e| e);
        let r = if got == want { "OK" } else if got.starts_with("ERR") { "NET" } else { "MISMATCH" };
        println!("| {what} | {got} | {want} | {r} |");
    }
}
