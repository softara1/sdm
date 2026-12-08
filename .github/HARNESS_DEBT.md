# CI harness debt (do not normalize red CI)

Known failing or unreliable CI checks as of v1.0.1 (Dec 8). None come from app code.

- guimatrix / featurematrix (EN+AR): FAIL rows from the runner GUI harness (pause after a fast localhost download completes, 3 simultaneous downloads, category labels, Arabic runs listing 0 items). Same pattern on Dec 6. Fix: slower test server, UIA-based checks instead of coordinate clicks.
- fxtest: needs a draft release with the signed xpi; fails when none exists.
- installcycle: downloads old v2/v3 installers from expired run artifacts. Repoint to released installers or retire.
- Brave HKLM/HKCU policy auto-install paths do not load the extension on the runner.
