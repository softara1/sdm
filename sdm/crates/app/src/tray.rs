//! The notification-area icon (IDM: "IDM menu pops up when you right click on IDM icon"
//! [IDM-doc]). Left click brings the window back; right click shows the menu. The menu's
//! contents are ours ([unknown] IDM's exact items, lab). Windows, macOS (menu bar) and Linux
//! (StatusNotifierItem over D-Bus: KDE, GNOME with its AppIndicator extension).

use std::sync::mpsc::{Receiver, Sender, channel};
use std::sync::{Arc, Mutex};

use tray_icon::menu::{
    CheckMenuItem, Menu, MenuEvent, MenuId, MenuItem, PredefinedMenuItem, Submenu,
};
use tray_icon::{MouseButton, MouseButtonState, TrayIcon, TrayIconBuilder, TrayIconEvent};

/// What the tray asks the app to do.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum TrayCmd {
    Show,
    AddUrl,
    Batch,
    LimiterOn,
    LimiterOff,
    Scheduler,
    StartQueue,
    StopQueue,
    Options,
    Exit,
    /// "Downloads in progress" → a download: its progress window, shown again (#63).
    ShowDownload(u64),
    /// "Restore all download windows": every hidden progress window, shown again.
    RestoreAll,
}

/// Whether a tray shows SDM's icon at all, so hiding a window there can be undone. Windows and
/// macOS (the menu bar) always have one; on Linux only when a StatusNotifierItem host runs (#59),
/// asked each time: it may come and go.
pub fn available() -> bool {
    #[cfg(target_os = "linux")]
    return crate::unix::tray_host();
    #[cfg(not(target_os = "linux"))]
    true
}

/// The longest download name in the tray menu, in characters (the rest ends in "…").
const MENU_NAME_MAX: usize = 48;

/// SDM's notification-area icon is registered under this GUID ("3c9f1a7b-5d2e-48b4-9f61-7a2c3d4e5f60").
/// A GUID keeps the icon's shell settings (where it sits, shown or in the overflow) across runs
/// and updates, and lets win32.rs ask the shell about it by GUID alone, without the hidden
/// window's per-run id.
pub(crate) const TRAY_ICON_GUID: u128 = 0x3c9f1a7b5d2e48b49f617a2c3d4e5f60;

pub struct Tray {
    limiter_on: CheckMenuItem,
    limiter_off: CheckMenuItem,
    /// Start and Stop main download queue: one of them enabled, as the queue runs.
    start_queue: MenuItem,
    stop_queue: MenuItem,
    queue_running: std::cell::Cell<Option<bool>>,
    tray: TrayIcon,
    /// The tip shown and when, so the shell is told at most once a second.
    tip: std::cell::RefCell<(String, Option<std::time::Instant>)>,
    rx: Receiver<TrayCmd>,
    /// "Downloads in progress": one entry per running download, rebuilt when they change.
    #[allow(dead_code)]
    downloads: Submenu,
    shown_downloads: std::cell::RefCell<Vec<(u64, String)>>,
    /// The menu itself, and the running downloads listed in it (inline, below "Open SDM"), each
    /// with the text it shows now ("37%  name").
    menu: Menu,
    inline: std::cell::RefCell<Vec<(u64, MenuItem, String)>>,
    download_ids: Arc<Mutex<Vec<(MenuId, u64)>>>,
    /// Every entry with its English text, to translate again when the language changes.
    labels: Vec<(Entry, &'static str)>,
    /// What [`Tray::visible`] last saw and when: the minimize path asks every frame, and the
    /// shell shouldn't be asked that often (a second of staleness is enough).
    #[cfg(any(target_os = "windows", target_os = "macos"))]
    visible_checked: std::cell::Cell<Option<(bool, std::time::Instant)>>,
}

/// A menu entry whose text is translated.
enum Entry {
    Item(MenuItem),
    Check(CheckMenuItem),
    Sub(Submenu),
}

impl Tray {
    /// Whether the shell is really showing the icon. `tray-icon` ignores a failed
    /// `Shell_NotifyIcon(NIM_ADD)` (it waits for the taskbar to be recreated), so `Tray::new`
    /// returning `Some` doesn't mean the user can see or click the icon. Asking for its rect is
    /// the only way to know. Linux has no such query: its [`available`] stands for it.
    #[cfg(any(target_os = "windows", target_os = "macos"))]
    pub fn visible(&self) -> bool {
        // Off-screen tests can't make the shell answer reliably: the variable says what to
        // answer (the startup tray test uses it with SDM_TEST_TRAY).
        if let Some(v) = std::env::var_os("SDM_TEST_TRAY_VISIBLE") {
            return v == "1";
        }
        if let Some((shown, checked)) = self.visible_checked.get()
            && checked.elapsed() < std::time::Duration::from_secs(1)
        {
            return shown;
        }
        self.visible_now()
    }

    /// [`visible`] without the one-second cache: closing asks once and must not use an answer
    /// from before the icon went away.
    #[cfg(any(target_os = "windows", target_os = "macos"))]
    pub fn visible_now(&self) -> bool {
        if let Some(v) = std::env::var_os("SDM_TEST_TRAY_VISIBLE") {
            return v == "1";
        }
        // Windows: the crate's `rect()` takes only S_OK, but the shell answers S_FALSE for an
        // icon kept in the overflow (still reachable through the arrow) — read as "no icon",
        // closing the window then minimized to the taskbar instead of hiding (the × bug).
        // Asking by GUID takes both answers as the icon being there.
        #[cfg(target_os = "windows")]
        let shown = crate::win32::tray_icon_present();
        #[cfg(target_os = "macos")]
        let shown = self.tray.rect().is_some();
        self.visible_checked
            .set(Some((shown, std::time::Instant::now())));
        shown
    }

    /// The icon and its menu; events wake `ctx`. None if the shell refuses the icon.
    pub fn new(ctx: &egui::Context, rgba: Vec<u8>, size: u32, limiter: bool) -> Option<Tray> {
        let menu = Menu::new();
        let mut items = Vec::new();
        let mut labels = Vec::new();
        // Labels are translated here and again by `relabel` when the language changes.
        let mut add = |m: &Menu, label: &'static str, cmd: TrayCmd| {
            let item = MenuItem::new(crate::i18n::t(label), true, None);
            items.push((item.id().clone(), cmd));
            m.append(&item).ok();
            labels.push((Entry::Item(item.clone()), label));
            item
        };
        add(
            &menu,
            crate::i18n::mark("Open SDM"),
            TrayCmd::Show,
        );
        menu.append(&PredefinedMenuItem::separator()).ok();
        let mark = crate::i18n::mark;
        // The running downloads are listed here (one entry each, "37%  name"), then this item.
        // i18n: tray menu: shows every progress window that was hidden in the notification area
        add(&menu, mark("Restore all download windows"), TrayCmd::RestoreAll);
        menu.append(&PredefinedMenuItem::separator()).ok();
        add(&menu, mark("Add new download"), TrayCmd::AddUrl);
        add(&menu, mark("Add batch download"), TrayCmd::Batch);
        // i18n: tray menu: a submenu of the downloads now running; choosing one shows its progress window
        let downloads_label = mark("Downloads in progress");
        let downloads = Submenu::new(crate::i18n::t(downloads_label), false);
        menu.append(&PredefinedMenuItem::separator()).ok();
        let limiter_label = mark("Speed Limiter");
        let limiter_menu = Submenu::new(crate::i18n::t(limiter_label), true);
        // i18n: verb: turn the Speed Limiter on
        let on_label = mark("Turn on");
        // i18n: verb: turn the Speed Limiter off
        let off_label = mark("Turn off");
        let limiter_on = CheckMenuItem::new(crate::i18n::t(on_label), true, limiter, None);
        let limiter_off = CheckMenuItem::new(crate::i18n::t(off_label), true, !limiter, None);
        limiter_menu.append(&limiter_on).ok();
        limiter_menu.append(&limiter_off).ok();
        menu.append(&limiter_menu).ok();
        // i18n: noun: opens the Scheduler (the tool that starts queues on time)
        add(&menu, mark("Scheduler"), TrayCmd::Scheduler);
        let start_queue = add(
            &menu,
            mark("Start main download queue"),
            TrayCmd::StartQueue,
        );
        let stop_queue = add(&menu, mark("Stop main download queue"), TrayCmd::StopQueue);
        // i18n: plural noun: opens the Options window (settings)
        add(&menu, mark("Options"), TrayCmd::Options);
        menu.append(&PredefinedMenuItem::separator()).ok();
        // i18n: verb: quit the app
        add(&menu, mark("Exit"), TrayCmd::Exit);
        drop(add);
        items.push((limiter_on.id().clone(), TrayCmd::LimiterOn));
        items.push((limiter_off.id().clone(), TrayCmd::LimiterOff));

        let icon = tray_icon::Icon::from_rgba(rgba, size, size).ok()?;
        let tray = TrayIconBuilder::new()
            .with_menu(Box::new(menu.clone()))
            .with_menu_on_left_click(true)
            .with_tooltip(crate::main_title())
            .with_icon(icon)
            .with_guid(TRAY_ICON_GUID)
            .build()
            .ok()?;

        let (tx, rx) = channel();
        let wake = |tx: &Sender<TrayCmd>, ctx: &egui::Context| (tx.clone(), ctx.clone());
        let (icon_tx, icon_ctx) = wake(&tx, ctx);
        TrayIconEvent::set_event_handler(Some(move |e: TrayIconEvent| {
            // A left click opens the menu (the list of downloads); a double-click opens SDM.
            if let TrayIconEvent::DoubleClick {
                button: MouseButton::Left,
                ..
            } = e
            {
                let _ = icon_tx.send(TrayCmd::Show);
                icon_ctx.request_repaint();
            }
        }));
        let (menu_tx, menu_ctx) = wake(&tx, ctx);
        let download_ids: Arc<Mutex<Vec<(MenuId, u64)>>> = Arc::default();
        let ids = download_ids.clone();
        MenuEvent::set_event_handler(Some(move |e: MenuEvent| {
            let cmd = items
                .iter()
                .find(|(id, _): &&(MenuId, TrayCmd)| *id == e.id)
                .map(|(_, c)| *c)
                .or_else(|| {
                    ids.lock()
                        .ok()?
                        .iter()
                        .find(|(id, _)| *id == e.id)
                        .map(|(_, d)| TrayCmd::ShowDownload(*d))
                });
            if let Some(cmd) = cmd {
                let _ = menu_tx.send(cmd);
                menu_ctx.request_repaint();
            }
        }));
        labels.push((Entry::Sub(limiter_menu), limiter_label));
        labels.push((Entry::Sub(downloads.clone()), downloads_label));
        labels.push((Entry::Check(limiter_on.clone()), on_label));
        labels.push((Entry::Check(limiter_off.clone()), off_label));
        Some(Tray {
            tray,
            tip: Default::default(),
            limiter_on,
            limiter_off,
            start_queue,
            stop_queue,
            queue_running: std::cell::Cell::new(None),
            rx,
            downloads,
            shown_downloads: Default::default(),
            menu,
            inline: Default::default(),
            download_ids,
            labels,
            #[cfg(any(target_os = "windows", target_os = "macos"))]
            visible_checked: Default::default(),
        })
    }

    /// The commands since the last call.
    pub fn poll(&self) -> Vec<TrayCmd> {
        self.rx.try_iter().collect()
    }

    /// Translate the menu again (the interface language changed).
    pub fn relabel(&self) {
        for (entry, source) in &self.labels {
            let text = crate::i18n::t(source);
            match entry {
                Entry::Item(i) => i.set_text(text),
                Entry::Check(i) => i.set_text(text),
                Entry::Sub(i) => i.set_text(text),
            }
        }
    }

    /// Keep Start / Stop main download queue in step with the queue (the menu is only told
    /// when it changes).
    pub fn set_queue(&self, running: bool) {
        if self.queue_running.replace(Some(running)) != Some(running) {
            self.start_queue.set_enabled(!running);
            self.stop_queue.set_enabled(running);
        }
    }

    /// The icon's tip: the app's name, and while downloads run how many and how fast.
    pub fn set_tooltip(&self, tip: &str) {
        let mut last = self.tip.borrow_mut();
        let due = last
            .1
            .is_none_or(|t| t.elapsed() >= std::time::Duration::from_secs(1));
        if last.0 != tip && due {
            let _ = self.tray.set_tooltip(Some(tip));
            *last = (tip.to_owned(), Some(std::time::Instant::now()));
        }
    }

    /// The running downloads (id, name, percent), listed in the menu below "Open SDM", one entry
    /// each ("37%  name"). The list is rebuilt when the set changes; a percent that moves only
    /// changes the entry's text, so an open menu doesn't flicker.
    pub fn set_downloads(&self, running: &[(u64, String, Option<u8>)]) {
        let label = |name: &str, pct: Option<u8>| match pct {
            Some(p) => format!("{p}%  {}", short(name)),
            None => short(name),
        };
        let same_set = {
            let cur = self.inline.borrow();
            cur.len() == running.len() && cur.iter().zip(running).all(|(c, r)| c.0 == r.0)
        };
        if same_set {
            let mut cur = self.inline.borrow_mut();
            for (c, r) in cur.iter_mut().zip(running) {
                let text = label(&r.1, r.2);
                if c.2 != text {
                    c.1.set_text(&text);
                    c.2 = text;
                }
            }
            return;
        }
        for (_, item, _) in self.inline.borrow_mut().drain(..) {
            let _ = self.menu.remove(&item);
        }
        let mut ids = Vec::with_capacity(running.len());
        let mut listed = Vec::with_capacity(running.len());
        for (i, (id, name, pct)) in running.iter().enumerate() {
            let text = label(name, *pct);
            let item = MenuItem::new(&text, true, None);
            ids.push((item.id().clone(), *id));
            // After "Open SDM" and its separator.
            self.menu.insert(&item, 2 + i).ok();
            listed.push((*id, item, text));
        }
        if let Ok(mut d) = self.download_ids.lock() {
            *d = ids;
        }
        *self.inline.borrow_mut() = listed;
        *self.shown_downloads.borrow_mut() = running.iter().map(|r| (r.0, r.1.clone())).collect();
    }

    /// Keep the Speed Limiter checks in step with the app.
    pub fn set_limiter(&self, on: bool) {
        self.limiter_on.set_checked(on);
        self.limiter_off.set_checked(!on);
    }
}

/// A download's name as the tray menu shows it: at most MENU_NAME_MAX characters, the rest "…";
/// "&" doubled, which menus would read as a shortcut mark.
fn short(name: &str) -> String {
    let mut s: String = name.chars().take(MENU_NAME_MAX).collect();
    if name.chars().count() > MENU_NAME_MAX {
        s.push('…');
    }
    s.replace('&', "&&")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn menu_names_are_shortened_and_keep_their_ampersands() {
        assert_eq!(short("a & b.zip"), "a && b.zip");
        let s = short(&"x".repeat(60));
        assert_eq!(s.chars().count(), MENU_NAME_MAX + 1);
        assert!(s.ends_with('…'));
    }
}
