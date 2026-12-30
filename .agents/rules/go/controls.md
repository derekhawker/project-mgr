---
paths:
  - "project-manager-go/internal/ui/**/*.go"
---

# Go control components

- Use `appIconButton` in `buttons.go` for icon-only actions such as Refresh,
  modal close, and disclosure toggles. Supply an accessible `A11YLabel` and
  keep the square control size fixed so loading and disabled states do not jump
  or clip the glyph. Exception: the collapsed navigation-rail Create trigger is
  a full-width 62×28px raised `+` button built with `appButton` as specified in
  `sidebar.md`; do not shrink it to the square icon-button helper.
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
- Use `appButton` for action controls: non-ghost buttons reserve a 2px
  transparent edge, cap the radius at 2px, and gain depth from the shared
  offset `BoxShadow` (`appButtonShadow`) rather than a dark outline border;
  primary actions use C64 blue and destructive actions C64 red. Reserve
  `ButtonGhost` for flat navigation, tab, list, and menu rows. Standalone
  toolbar triggers such as Tools, Rules, and Show effective rules use raised
  buttons; quiet row triggers that only enter a delete mode stay ghost until
  the destructive confirmation. The raised `MenuButton` frame
  (`appRaisedMenuFrame`) uses the same transparent edge, radius, and shadow so
  it matches neighboring actions. The active nav item is a flat, shadowless
  ghost button painted from its destination accent `Colors`; destination nav
  items render under the scoped `appNavigationTheme` with
  `ThemeCfg.SizeFocusRing = 0`, so keyboard focus uses only the outside
  `FocusRing` glow and never paints go-gui's hard inset label-colored (white)
  selection border. Shadowed action buttons outside the rail keep the default
  inset focus outline because their elevation shadow suppresses the outside
  glow.
- Cap every corner radius at 2px: theme radii and explicit `gui.RadiusPx(...)`
  values are 2 or less, including circles and badges. Use the stacked grey
  surfaces (darker chrome for the rail, page background, panel, raised
  interior controls) instead of white cards; separate panels and sections with
  those tone steps and spacing rather than dark border outlines, and keep
  embedded terminals dark. Destination page headings stay on the page/panel grey
  with a small `accent.Fill` vertical marker and standard dark title text (no
  colored title text, background band, or tint); reserve `accent.Fill` for
  markers, filled controls, and active navigation.
- Keep a ticket row's primary **Work/Resume** action inline and put secondary
  row actions (**Change label…**, **Cancel ticket**, or archived **Restore
  ticket**) in the row's hamburger `MenuButton`. Omit unavailable actions and
  explain an active-session cancellation restriction with a menu subtitle.
- Render repository **Tools** menus through `repoToolsPopoverWithOptions`
  entries instead of one-off rows. Use `repoToolsSectionHeading` for visible
  group titles (for example **Open in…**), `repoToolsSubtitle` only for muted
  notes/loading/empty/error messages, and
  `repoToolsGroupHeading` with a `Source` for discovered command groups.
  Group headings use a distinct panel-grey band and heading semantics but no
  source marker because they are not clickable. Indent their script rows under
  the heading text and give those rows the 3×12 source marker (C64 blue for
  `package.json scripts`, C64 ochre for `Makefile targets`), while ordinary
  actions stay unmarked and start at the normal row inset. Keep the heading
  wording explicit about scripts vs targets so long menus stay scannable.
- Static content text (lists, readers, metadata, Markdown) should be selectable
  and copyable: use focusable `gui.Text`/`w.Markdown` with stable IDs and
  `FocusSkip: true` for non-tab-stop labels. Keep copied text clean; never
  inject invisible characters such as zero-width spaces to force wrapping—use
  layout width/wrapping instead. Do not make text nested inside a clickable
  control focusable (for example port-row summary/identity text or Pull Request
  row metadata inside its button): clicking that text moves focus to an inner
  shape and flickers the cursor/selection. Keep standalone static values such
  as port detail fields focusable, outside the row/action button.
- Multiline modal text fields should grow with content instead of pinning one
  fixed height: build them with `autoGrowMultilineInput` in
  `modal_component.go` (`Mode: gui.InputMultiline`, `Scrollable: true`,
  `Sizing: gui.FillFit`, cleared `Height`, explicit `MinHeight`/`MaxHeight`), so
  the field starts compact, expands as wrapped text is added, and caps before
  scrolling internally. Never put an explicit `Height` on a `FillFit` multiline
  input: go-gui adds `Height` to the content height so the field grows past
  its intended size. Do not freeze modal multiline fields with `FillFixed`; it
  leaves blank space on short text and does not satisfy the grow-with-content
  behavior.
- Leave `gui.WindowCfg.OnEvent` nil. go-gui disables idle pointer-move handling
  whenever `OnEvent` is non-nil, so every interior pointer move resets the
  cursor to an arrow before the next frame restores the hover cursor and
  flickers over buttons and selectable text. Deliver app fallback keyboard
  behavior through guarded, non-global `gui.Command`s registered in
  `window_commands.go` (`registerAppWindowCommands`), not a window event
  handler. When adding an unhandled-key fallback, register a command with a
  `CanExecute` guard; if a dependency offers an `OnEvent`-chaining option (for
  example go-term's standalone mode), keep it disabled so it cannot
  re-introduce the handler.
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
  actions use `wrappedWithTooltip`; destination rail items, the Create trigger,
  and the rail collapse/expand toggle intentionally have no tooltip.
- Prefer inspecting layout via the F12 inspector or a headless `TestRender`
  layout tree; use screenshots sparingly for native appearance questions.
