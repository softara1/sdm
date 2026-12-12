# CI harness debt (do not normalize red CI)

Known failing or unreliable CI checks as of v1.0.1 (Dec 8). None come from app code.

- guimatrix / featurematrix (EN+AR): FAIL rows from the runner GUI harness (pause after a fast localhost download completes, 3 simultaneous downloads, category labels, Arabic runs listing 0 items). Same pattern on Dec 6. Fix: slower test server, UIA-based checks instead of coordinate clicks.
- fxtest: needs a draft release with the signed xpi; fails when none exists.
- installcycle: downloads old v2/v3 installers from expired run artifacts. Repoint to released installers or retire.
- Brave HKLM/HKCU policy auto-install paths do not load the extension on the runner.
- cargo test of mdm-app does not compile in this repo: its tests include_str! .github/ISSUE_TEMPLATE/bug.yml and crash.yml, which are not here. The cargotest workflow excludes mdm-app; add the two form files (or gate the tests) to cover it.
- cargo test failures not from code: mdm-crash e2e (needs examples/crashy, not in this repo), mdm-ipc schema_file_is_current (docs/automation-api.schema.json not in this repo), mdm-tools openpgp/update tests (4): predate v1.0.1 (fixtures and keys untouched since repo cleanup commit 6656f9d; not a CRLF checkout issue, .gitattributes did not fix them); cause unknown, likely the old MDM-signed fixture no longer matches the key in this repo.

- crash e2e (crates/crash/tests/e2e.rs): the 3 tests need Breakpad .sym files for crashy.exe (the pdb is built, but no .sym is made in the test run), so function names are not checked. The report itself and its Signature work.
