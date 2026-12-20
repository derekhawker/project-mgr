---
paths:
  - "project-manager-go/**/*.go"
---

# Go control components

- Use `appIconButton` in `buttons.go` for icon-only actions such as Refresh,
  modal close, and disclosure toggles. Supply an accessible `A11YLabel` and
  keep the square control size fixed so loading and disabled states do not jump
  or clip the glyph.
- Use `appLabeledIconButton` for compact text actions with an icon. Let the
  button fit its label and icon (`FitFit`) with an optional `MinWidth` for
  row alignment; never pin a fixed `Width` that can clip the icon or label.
- Prefer a shared icon glyph from `appIconPaths` rather than ad hoc text or
  platform symbols. Loading icon buttons replace the glyph with the theme
  spinner inside the same footprint.
- Static content text (lists, readers, metadata, Markdown) should be selectable
  and copyable: use focusable `gui.Text`/`w.Markdown` with stable IDs and
  `FocusSkip: true` for non-tab-stop labels. Keep copied text clean; never
  inject invisible characters such as zero-width spaces to force wrapping—use
  layout width/wrapping instead.
- Labels inside clickable go-gui controls (buttons, menu items, tabs, select
  options) are painted by the widget and are not selectable/copyable in the
  pinned go-gui version. Do not try to force selection there; document the
  limitation when a user expects to copy a control label. Put copyable values
  in adjacent static text instead.
- Prefer inspecting layout via the F12 inspector or a headless `TestRender`
  layout tree; use screenshots sparingly for native appearance questions.
