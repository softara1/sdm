// Version info and icon of the Windows program (Explorer's Details tab).
fn main() {
    #[cfg(windows)]
    if std::env::var("CARGO_CFG_TARGET_OS").as_deref() == Ok("windows") {
        println!("cargo:rerun-if-changed=../app/assets/icons/app/mdm.ico");
        let mut res = winresource::WindowsResource::new();
        res.set_icon("../app/assets/icons/app/mdm.ico")
            .set("ProductName", "Sudan Download Manager")
            .set("FileDescription", "Sudan Download Manager browser host")
            .set("OriginalFilename", "sdm-nmhost.exe")
            .set("InternalName", "sdm-nmhost")
            .set("CompanyName", "Softara Team")
            .set(
                "LegalCopyright",
                "© Awad Alsudani / Softara Team. Based on Mister Download Manager, (C) Ahmed Nefzaoui, GPL-3.0-or-later",
            );
        if let Err(e) = res.compile() {
            println!("cargo:warning=exe info not embedded: {e}");
        }
    }
}
