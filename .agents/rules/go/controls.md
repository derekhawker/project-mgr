---
paths:
  - "project-manager-go/internal/ui/widgets/**/*.go"
  - "project-manager-go/internal/ui/views/**/*.go"
  - "project-manager-go/internal/ui/batch_tickets.go"
  - "project-manager-go/internal/ui/change_review_ui.go"
  - "project-manager-go/internal/ui/create_ticket.go"
  - "project-manager-go/internal/ui/docs.go"
  - "project-manager-go/internal/ui/main.go"
  - "project-manager-go/internal/ui/model_selector.go"
  - "project-manager-go/internal/ui/model_state.go"
  - "project-manager-go/internal/ui/navigation.go"
  - "project-manager-go/internal/ui/newwork.go"
  - "project-manager-go/internal/ui/pending_inputs.go"
  - "project-manager-go/internal/ui/ports_editor.go"
  - "project-manager-go/internal/ui/ports.go"
  - "project-manager-go/internal/ui/pull_requests.go"
  - "project-manager-go/internal/ui/pull_request_tools.go"
  - "project-manager-go/internal/ui/quick_requests.go"
  - "project-manager-go/internal/ui/recent_tickets_page.go"
  - "project-manager-go/internal/ui/repository_page.go"
  - "project-manager-go/internal/ui/repo_tools.go"
  - "project-manager-go/internal/ui/settings.go"
  - "project-manager-go/internal/ui/sidebar.go"
  - "project-manager-go/internal/ui/ticket_actions.go"
  - "project-manager-go/internal/ui/ticket_management.go"
  - "project-manager-go/internal/ui/ticket_views.go"
  - "project-manager-go/internal/ui/window_commands.go"
  - "project-manager-go/internal/ui/workspaces_page.go"
  - "project-manager-go/internal/ui/workspace_terminal.go"
  - "project-manager-go/internal/ui/work_ticket.go"
---

# Go control components

## Shared ownership and design

- Palette, elevation, geometry, border treatment, and control dimensions belong
  to [the TorOS design system](../../../docs/toros-design-system.md) and the
  shared widget implementations. Do not encode exact colors, fills, borders,
  shadows, radii, fonts, padding, or pixel sizes in rules or feature code;
  change the shared helper/design system deliberately and verify appearance
  natively.
- Use the shared widgets and wrappers instead of raw go-gui config:
  `appIconButton` / `appLabeledIconButton`, `appActionButton` /
  `appPrimaryButton` / `appDangerButton` / `appGhostButton` / `appFlatButton` /
  `appListRowButton` / `appMenuButton` / `appSelectedButton`,
  `appModalCancelButton` / `appModalCloseButton`, `appInput`, `appSelect` /
  `appCombobox` (both route through `appDropdown`), `appCheckbox`, `appRadio`,
  `appSwitch`, `appProgressBar`, `appSegmentedControl`, `appAlertBanner` /
  `appAlertCloseButton`, `appScrollable`, `appListDivider` /
  `appJoinListDividers`, `appTooltip` / `wrappedWithTooltip`, `appPopover` /
  `appPopoverActionRow` / `appPopoverMenuTrigger`, and `appContextMenu` /
  `appBorderlessContextMenu`.
- Never call `gui.Input`, `gui.Select`, `gui.Combobox`, `gui.WithTooltip`, or a
  native `MenuButton` directly for a new control. `appIconButton` takes
  `Flat: true` only as a manual user-requested look-and-feel override, with a
  comment saying so. Never pass `ButtonGhost` to `appActionButton`; flat
  navigation/tab/list/menu rows use the flat/list/menu/selected helpers, not
  raised `ButtonGhost`. Every delete/destructive action, including icon-only
  actions, uses the danger variant. `appLabeledIconButton` fits its label and
  icon; never pin a fixed `Width` that can clip them.
- Icons come from `appIconPaths`. Loading icon buttons replace the glyph with
  the spinner inside the same fixed footprint (so loading/disabled states do not
  jump or clip). go-gui SVG icons render `currentColor` as a magenta parser
  sentinel: always set a color through `appButtonTextColor`,
  `appActionIconCfg`, `appButtonIconColor`, `appDecorativeIconColor`, or
  `appMenuIconColor`. Decorative icons resolve theme accents; structural
  chevrons stay muted. Menu-list icons use the menu ink through
  `appMenuIcon`/`appMenuIconColor`; do not use source colors or colored action
  icons on menu rows.

## Portal, popover, and menu invariants

- Pointer activation is release-gated: buttons, rows, triggers, breadcrumbs,
  toggles, segmented choices, and ticket-row actions show press feedback on
  press and activate only when the left-button release lands inside the pressed
  shape; releasing outside cancels. Route through `appClickOnRelease`; never
  wire a new pointer control to press-time action. Keyboard/assistive activation
  still runs immediately. Popover triggers use `appPopoverTriggerHandlers` so
  cancelled presses cannot leak into later keyboard activation.
- All popover menu triggers (Tools, global Create, Workspace Create,
  dropdowns) use `appPopoverMenuTrigger` with a real chevron; closed chevrons
  point toward where the menu opens, and rotate when open. Ticket-row actions
  use `appPopover` in icon-only ghost mode with menu separators and muted
  static subtitle rows; omit unavailable actions and explain an active-session
  cancellation restriction with a muted `__subtitle__` row. Ticket-row primary
  **Work/Resume** stays inline; secondary actions live in the hamburger
  popover.
- Open-state detection must go through `appPopoverIsOpen` (checks `EffID` and
  `ResolveID`): scoped popovers report open before their ID scope is active.
- `ContextMenu` call sites use `appContextMenu` under the scoped menu theme.
  Menus, popovers, dropdowns, context menus, and tooltips share
  `AppMenuTheme`; `appPopover` keeps the go-gui host transparent, borderless,
  and unpadded under `appPopoverHostTheme` while the animated inner pane owns
  the chrome, and `appBorderlessContextMenu` is the same menu under
  `AppBorderlessContextMenuTheme = AppMenuTheme.WithBorders(false)` (zero
  wrapper border/padding so ticket-sidebar rows fill it edge to edge). Never
  make `AppContextMenu` borderless globally: Change Review rows depend on its
  1px wrapper border for navigator alignment. Golden selection tint is reserved
  for menus, popovers, dropdowns, context menus, and tooltips; use
  `appMenuButton` for menu rows so they get the menu pane treatment.
- Tooltips route through `appTooltip`/`wrappedWithTooltip` and use menu surface
  styling. Format long comma-separated or unbroken values with visible spaces
  before passing them (do not add zero-width break characters) and verify the
  card fits. Icon-only controls and compact toolbar actions get a hover tooltip
  matching their action without replacing `A11YLabel`. The sidebar destination
  items and Create trigger intentionally have no tooltip; Workspaces toolbar
  actions use `wrappedWithTooltip`, and the Ports reset action uses
  `appTooltip`. An `appDropdown` trigger reveals its full selected value in a
  tooltip only when `appTruncateTextEnd` actually truncates it; do not register
  a tooltip for labels that fit. Grouped dropdown options use
  `AppDropdownSection` headings so filtering can match provider/company group
  text as well as option labels.
- Filterable dropdowns focus their filter field when opened. Up/Down move a
  keyboard-active option through the same filtered list order the pane renders,
  scrolling it into view; Enter selects the active option and closes the
  dropdown, and Escape closes and restores trigger focus. Expose the active
  option label and state in the accessibility tree, and reset list scroll on
  open and filter changes so the highlighted option is not offscreen.

## Selection, focus, and sidebar exceptions

- Selected/active controls route through `appSelectedButton`,
  `appListRowButton`, `appSelectedControlTheme`, or the documented helper so
  they share one stationary selected edge and no go-gui inset focus outline.
  Never restore the inset focus rectangle or a yellow focus glow; keyboard
  focus uses the single outside accent ring (`SizeFocusRing = 0`,
  `ColorBorderFocus`). Compensate a selected item's added outer border with one
  less pixel of horizontal padding so selected and resting content stay on the
  same column.
- Exceptions to shared selected styling: Workspace ticket-list rows use
  `appListRowButtonHighlight` (fill-only, no selected border); menu rows are
  fill-only without the selected outer edge; sidebar inner-pane selected rows
  use `appSidebarSelectedFillTheme` (fill-only, no border/focus perimeter). The
  active ticket-sidebar row uses `sidebarActiveTicketRowButton` and
  `sidebarActiveTicketRowFrame`: constant fill in every state, no hover/press/
  focus change or own shadow, and two opaque 1px top/bottom rules stacked inside
  the row bounds with no event handlers so they scroll/clip with the row and
  the scrollbar stays painted over them. Never cover or hide the ticket-list
  scrollbar to fake that edge. Sidebar bottom destination buttons keep the
  default raised variant and mark selection with the shared outer border and
  bold ink.
- There is no ticket-sidebar collapse toggle, navigation rail, title strip, or
  gutter; the sidebar stays at its fixed width on every workbench tab. The
  sidebar Create trigger is a full-width labeled popover trigger (see
  `sidebar.md`), not the square icon-button helper; its wrapper does not
  propagate Fill, so derive its width from the shared sidebar constants.
- Inset/recessed hardware edges darken on the left/top only; outset/raised
  edges darken on the right/bottom only. Never put a recessed edge on all four
  sides or draw a square backing behind a circular control.
- Render checkboxes, radios, switches, progress bars, and segmented controls
  through their shared helpers. Segmented controls expose one named radio
  group, one Tab stop, and one selected value; Left/Right and Home/End select
  and update the list; `BadgeA11YLabel` is caller-provided accessible copy, not
  product text in the shared widget; `FillFixed` keeps the outer track height
  intact with its border. Switches have no focus outline, toggle on Space/Enter,
  and activate pointer clicks on release. Keep keyboard focus visible on the
  external accent border.

## Content and interaction gotchas

- Alerts use `appAlertBanner` as separate stacked strips in the content column;
  never hand-roll neutral banners or add toasts. Every top alert is dismissible
  through the shared ghost close button with label **Dismiss alert**.
  Waiting-input rows are static title/context layouts with an explicit raised
  **Open session** button, never a whole-row click-through; omit request
  kinds/IDs here and keep those details in the work-page panel. Waiting-input
  failures show above retained rows; archive failures list one
  `Workspace · filename — reason` line each.
- Repository Tools menus render through `repoToolsPopoverWithOptions` entries:
  `repoToolsSectionHeading` for visible group titles, `repoToolsSubtitle` only
  for muted notes/loading/empty/error, `repoToolsGroupHeading` with `Source`
  for discovered command groups, and a black menu-ink `play` icon on every
  clickable row. Script rows indent under their group heading; keep wording
  explicit about scripts vs targets.
- Static content text (lists, readers, metadata, Markdown) must be selectable
  and copyable: use focusable `gui.Text`/`w.Markdown` with stable IDs and
  `FocusSkip: true` for non-tab-stop labels. Never inject zero-width characters
  to force wrapping; use layout width/wrapping. Do not make text nested inside a
  clickable control focusable (for example port-row identity or PR-row
  metadata inside a button) because clicking moves focus to an inner shape and
  flickers the cursor; keep standalone values outside the row/action button.
  Labels inside clickable go-gui controls are painted by the widget and are not
  selectable in the pinned version: document that limitation and put copyable
  values in adjacent static text instead.

## Input and scrollbar edge cases

- Inputs route through `appInput`; their fill stays constant in every state (no
  hover/active/focus fill tints, no restored yellow hover backgrounds), and
  input text/placeholders stay dark even inside sidebars. Multiline inputs keep
  the stock scroll system for interaction but paint the TorOS scrollbar through
  a non-interactive `gui.DrawCanvas` overlay in
  `internal/ui/widgets/scrollbars.go`. The local go-gui fork fits textarea bar
  geometry inside the field border; `appInput` reserves trailing right/bottom
  padding so text clears the overlay. Never restore a painted white stock input
  track or let the overlay cover text.
- Wrap every scrollable container with `appScrollable` (caller padding/spacing
  stays on the inner column so dividers/rows reach the edge; scrolling axis is
  hidden when content fits). Never add raw `Scrollable: true` containers or
  go-gui's thin default bar. The palette follows the surface fill through
  `appScrollbarPaletteForSurface` (dark surfaces get the dark palette);
  `appScrollbarThumbWith`/`appScrollbarTrackWith` build the shared views.
  Scrollbars overlay the trailing edge and are painted after content, so they
  stay visible and flush with the panel edge. Route dropdown/combobox option
  lists through `appScrollable` too. Never add an overlay that hides the
  ticket-list scrollbar.
- Stacked lists use the full-width dividers in
  `internal/ui/widgets/components.go`: `appListDivider` for one rule and
  `appJoinListDividers` between adjacent items; `sidebarRowDivider` delegates
  to the shared helper. Menus use the golden menu separators instead.

## go-gui pitfalls

- Leave `gui.WindowCfg.OnEvent` nil. go-gui disables idle pointer-move handling
  whenever `OnEvent` is non-nil, so every interior pointer move resets the
  cursor to an arrow before the next frame restores hover and flickers over
  buttons/selectable text. Keep custom controls (`appCheckbox`, `appRadio`,
  `appSwitch`) on a static `gui.HoverStyle` plus hover fill read from
  `ctx.Window.IsHovered(ctx.EffID(id))` in `AmendLayout`; keep breadcrumbs on a
  static hover style. Preserve the local go-gui fork's `hoverStatic: true`
  deviation on stock Input (`third_party/go-gui/gui/view_input.go`) so moving
  inside a modal input keeps the I-beam cursor. Deliver app fallback keyboard
  behavior through guarded, non-global `gui.Command`s in
  `window_commands.go` (`registerAppWindowCommands`), never a window event
  handler. If a dependency offers an `OnEvent`-chaining option (for example
  go-term standalone mode), keep it disabled.
- Multiline modal fields use `appInput(autoGrowMultilineInput(...))` from
  `internal/ui/widgets/modal_component.go`; never put an explicit `Height` on a
  `FillFit` multiline input (go-gui adds `Height` to content height) and never
  freeze it with `FillFixed`. Wire workflow modal fields through
  `modalEnterSubmit(cfg, submit)` after `autoGrowMultilineInput` so Enter
  submits and Shift+Enter inserts a newline; keep validation/busy guards inside
  the submit action. See `modals.md`.
- Prefer the F12 inspector or a headless `TestRender` layout tree for layout
  inspection; reserve screenshots for native appearance questions.
