# Private SDM main window prototype

This is an opt-in working prototype, not a version bump, a release, or an installer. Based on `ea958d6fc6ab9315f844f0d7133cd8b1d728380b`. No download engine, browser extension, installer workflow, window frame/close logic, or network protocol was changed.

## Run in a separate profile

From `sdm`, run `cargo build --locked -p mdm-app` using the normal toolchain and platform development prerequisites. Use a new local, temporary directory for the profile; do not point at an existing installation's profile. Ordinary builds do not activate the prototype unless both environment variables are present:

```powershell
$env:SDM_REFERENCE_UI = '1'
$env:SDM_DATA_DIR = Join-Path $env:TEMP ('sdm-reference-' + [guid]::NewGuid())
& .\target\debug\sdm.exe
```

The private package recipe can instead set `SDM_BUILD_PRIVATE_REFERENCE_UI=1` for the **build process only**. That binary activates the reference UI on normal launch without changing profile lookup or setting a persistent flag. Ordinary build and release commands must leave this variable unset. This does not isolate the installer, browser registration, or profile; use a disposable Windows test account or snapshot and verify ordinary launch from the installed shortcut and the cold browser-host route.

The existing Windows installer and its 1.0.2 review should not be replaced by this prototype. For Windows QA, use a disposable Windows VM or a test account without personal browser profiles and no public network endpoints. Choose the Arabic language at first run and use synthetic files or a loopback HTTP server only. Test Windows 10 if available, then Windows 11, with 100% and 125% scaling. Verify file-info handoff, sort, selection, focus, stop/resume, a complete transfer with checksum, and the native close button with and without an active transfer. Package or publish nothing during this pass.

Linux capture from an isolated headless display (requires Pillow with X11, Xvfb and xdotool; the runner uses display `:138` and a loopback-only HTTP fixture):

```sh
python3 tools/lab/reference-ui/linux_capture.py target/debug/sdm /tmp/sdm-reference-review
TEST_LANG=en python3 tools/lab/reference-ui/linux_capture.py target/debug/sdm /tmp/sdm-reference-review
```

Pass `TEST_REFERENCE_SIZE=1` for a 1252×781 Linux client capture matched to the reference client crop. On an authorized isolated Windows desktop, `windows_smoke.ps1 -Exe ./target/debug/sdm.exe -Output path.png` checks the Arabic filter and saves one clean screenshot. `-PrivateLog` is for the one authorized private Actions run only.

Test suite: `cargo test -p mdm-app --bin sdm --locked`. Run off-screen with only an isolated test user's profile. The capture harness gives the UI two live test downloads and a synthetic paused and completed row; checks real selection, pause and resume, and verifies the inline URL opens the existing address dialog. Monitor the main window with no transfer progress dialog over it for the visual comparison. An active filter screenshot is a view of the two live transfers, not a new download test on another platform.

## Scope and gaps

- The Arabic table retains RTL reading order. Only in Arabic, the navigation is physically right and the download pane is left. Its lower cards read physically left to right as promotion, statistics, flag. The Windows Arabic prototype uses a custom blue caption with controls left and title right, backed by the existing Windows frame code. English keeps the pre-existing layout and caption behavior. For local non-Windows visual testing only, set `SDM_REFERENCE_CAPTION_PREVIEW=1` to show the same drawn caption instead of the window manager decorations; this does not test Win32. The URL remains editable as LTR data; the existing confirmation and routing handle validation, login, torrent/magnet links and duplicates.
- A fresh prototype profile gets six reference columns. Other columns remain available from the header menu. The existing category tree remains in the classic layout, reachable via View or the prototype's More menu. The remaining native dialogs and menu bar are not redesigned. At very small sizes the classic layout is used; at compact sizes the dashboard cards disappear to leave room for the table.
- The header download mark, rocket, flag and controls are drawn in the application; no pixels or third-party logos were copied from the reference. The packaged SDM icon remains unchanged; the table keeps system/file-type icons. There is no new trash/history system, cumulative runtime, invented storage percentage, paid tier, or release version. Free space is for the general download location. The overview uses real counts and aggregate transfer rate.
- Actual Windows desktop rendering, the Windows-native close button on this standalone prototype, high-DPI QA, full feature regression, and launch/performance comparison remain to be done. Do not interpret Linux evidence as Windows coverage.

## Next desktop diagnostic (local only, not yet run on Windows)

Run `windows_window_diagnostics.ps1 -Exe .\target\debug\sdm.exe -Output C:\qa\sdm-frame.png` from PowerShell 7 on an authorized disposable interactive Windows desktop, with `C:\qa` already present and private. It creates an isolated profile, checks the exact Arabic root title and unique unowned HWND, logs the same-process window inventory and verifies seeded data through IPC. It saves one full outer-window PNG before the accessibility assertion so the early row failure does not suppress visual evidence. A screenshot is preliminary until inspected, and verifies neither the title buttons nor the package. Default is local output only. The explicit PrivateDiagnosticLog switch encodes the single synthetic PNG in private logs; only use it when authorized. Windows execution and importing the PowerShell UI Automation assemblies are still unverified for this harness.

Before a client handoff, compare the entire Arabic window against the selected visual target at 100% and 125% DPI. The Arabic right-hand sidebar is implemented; the optional dark concept is not. Record native versus custom frame choice; test maximize/restore and minimize to taskbar, X with and without keep-running and active transfers, tray reopen or taskbar fallback, orderly exit and relaunch/queue recovery, transfer completion/checksum, browser capture and clean install/upgrade on disposable profiles. An installer for the user needs its own verification and exact identity (SHA-256) on the eventual delivery channel. This diagnostic deliberately does not click native buttons or create a package.
