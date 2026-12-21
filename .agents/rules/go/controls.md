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
- Tint button SVG icons from the button variant with `appButtonIconColor`
  (or set `IconCfg.Color` explicitly). go-gui SVG icons keep their own colors
  and `currentColor` otherwise renders as the parser's magenta sentinel; the
  app helper keeps the label hue at a quieter opacity so icons on Primary and
  Danger buttons match their labels.
- Keep a ticket row's primary **Work/Resume** action inline and put secondary
  row actions (**Change label…**, **Cancel ticket**, or archived **Restore
  ticket**) in the row's hamburger `MenuButton`. Omit unavailable actions and
  explain an active-session cancellation restriction with a menu subtitle.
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
- Tooltips use `gui.WithTooltip`, whose card caps at 300px and wraps at word
  boundaries. Format long comma-separated or unbroken values with visible
  spaces (for example `", "` and spaced ranges) before passing them as tooltip
  text, and verify the card fits; do not rely on a single unspaced token run or
  add zero-width break characters.
- Give icon-only controls and compact toolbar actions a hover tooltip matching
  their action, without replacing their `A11YLabel`. The Workspaces toolbar
  actions and collapsed navigation rail destination/Create controls use
  `wrappedWithTooltip`; the rail collapse/expand toggle intentionally has no
  tooltip.
- Prefer inspecting layout via the F12 inspector or a headless `TestRender`
  layout tree; use screenshots sparingly for native appearance questions.
