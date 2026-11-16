# Third-party notices - Munazzil (منزّل)

Munazzil is built with Go and the Gio toolkit. Full license texts for every
dependency are in the `licenses/` directory of this source bundle.

## Direct dependencies

- **Gio UI toolkit** (`gioui.org`, `gioui.org/shader`, `gioui.org/cpu`) -
  dual-licensed MIT OR Unlicense. Copyright (c) 2019 The Gio authors.
- **Gio extensions** (`gioui.org/x`) - dual-licensed MIT OR Unlicense.
  Copyright (c) 2019 The Gio authors. Provides the right-click context-area
  widget used in the add-link dialog.
- **sqweek/dialog** (`github.com/sqweek/dialog`) - ISC license.
  Copyright (c) 2018, the dialog authors. Native Windows folder picker
  (SHBrowseForFolder) for the save-to choice; CGO-free.
- **TheTitanrain/w32** (`github.com/TheTitanrain/w32`) - BSD-style license.
  Copyright (c) 2010-2012 The w32 Authors. Win32 bindings used by
  sqweek/dialog on Windows.
- **go-text/typesetting** (`github.com/go-text/typesetting`,
  `github.com/go-text/typesetting-utils`) - dual-licensed MIT OR Unlicense.
  Provides Unicode shaping and bidirectional text handling.
- **golang.org/x/*** (`image`, `text`, `exp`, `sys`, `net`, `crypto`,
  `sync`, `term`, `mod`, `tools`, `mobile`, `exp/shiny`) - BSD 3-clause.
  Copyright 2009 The Go Authors.
- **godbus/dbus** - BSD 2-clause. Copyright (c) 2013, Georg Reinke. (Linux only.)
- **jezek/xgb** - BSD-style. (Linux only.)
- **go-gl/glfw** - BSD-style. (Desktop OpenGL driver.)
- **eliasnaur.com/font**, **dmitri.shuralyov.com/gpu/mtl** - see license texts.

## Bundled font

- **Cairo** (static Regular instance), `ui/assets/cairo.ttf` - SIL Open Font
  License 1.1 (`licenses/FONT_Cairo_OFL.txt`). Copyright 2009 The Cairo
  Project Authors (https://github.com/googlefonts/cairo). Downloaded from
  github.com/google/fonts and instanced with fonttools.
