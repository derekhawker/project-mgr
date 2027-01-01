---
paths:
  - "project-manager-go/internal/ui/widgets/**/*.go"
  - "project-manager-go/internal/ui/views/**/*.go"
  - "project-manager-go/internal/ui/batch_tickets.go"
  - "project-manager-go/internal/ui/change_review_ui.go"
  - "project-manager-go/internal/ui/create_ticket.go"
  - "project-manager-go/internal/ui/docs.go"
  - "project-manager-go/internal/ui/main.go"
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

- Use `appIconButton` (implemented in `internal/ui/widgets/buttons.go`) for icon-only actions such as Refresh,
  modal close, and disclosure toggles. Supply an accessible `A11YLabel` and
  keep the square control size fixed so loading and disabled states do not jump
  or clip the glyph. Exception: the collapsed navigation-rail Create trigger is
  a full-width 62×28px white inline `+` button built with `appButton` as specified in
  `sidebar.md`; do not shrink it to the square icon-button helper.
- Use `appLabeledIconButton` for compact text actions with an icon. Let the
  button fit its label and icon (`FitFit`) with an optional `MinWidth` for
  row alignment; never pin a fixed `Width` that can clip the icon or label.
- Prefer a shared icon glyph from `appIconPaths` rather than ad hoc text or
  platform symbols. Loading icon buttons replace the glyph with the theme
  spinner inside the same footprint. Use `appDecorativeIcon` /
  `appDecorativeIconColor` for non-button folder, file, status, and tab icons
  so they carry the colorful TorOS hardware accents (golden folders, blue
  files/tickets, green terminal/check, lavender branches, cyan ports, ochre
  list/caution/pause, red trash/errors, purple pencil); structural chevrons
  stay muted.
- Button SVG icons match the dark label ink whenever the button is not the
  default (`ButtonSecondary`) variant or puts text beside the icon; use
  `appButtonTextColor`/`appActionIconCfg` so icon and label match, or
  `appButtonIconColor` for icon-only controls. Only an icon-only default
  button keeps its icon at 75% opacity. Raised default/primary/danger buttons
  and action icons keep dark ink even when built inside the sidebar scope
  (wrap them in `appControlTheme`); decorative icons inside sidebars
  resolve the darkened `torOSSidebarIcon*` accents. go-gui SVG icons keep their own colors
  and `currentColor` otherwise renders as the parser's magenta sentinel; always
  set a color. Menu-list icons are always black `torOSMenuInk` through
  `appMenuIcon`/`appMenuIconColor`; `appMenuButtonCfg`, dropdown options, and
  Tools play icons force the same ink. Primary fills use the scrollbar blue
  face (`torOSPrimaryFace` `#A0CDF0`) with a dark blue outline; danger fills
  use the muted brick-red `torOSDangerFace` `#EDC3BA` with the dark red
  `torOSDangerBorder` `#8C3E34` outline.
- Follow [the TorOS design system](../../../docs/toros-design-system.md) for
  the palette, elevation, geometry, and control treatments.
- Top-of-content alerts (preference, archive, and waiting-input) use the
  shared `appAlertBanner` (implemented in `internal/ui/widgets/alerts.go`) as separate stacked strips in the
  content column; do not hand-roll neutral banners or add toasts. Attention
  alerts use `torOSAlertWarningFill` with a `caution` icon; error alerts use
  `torOSAlertErrorFill` with a `circleX` icon, both with dark `torOSText` ink
  and 2px semantic borders. Every top alert is dismissible with the shared
  ghost close X (`appAlertCloseButton`, 24px button, 14px `close` icon,
  A11YLabel **Dismiss alert**). Waiting-input rows are static title/context
  layouts with an explicit raised **Open session** button (never a whole-row
  click-through) and omit request kinds/IDs; keep those details in the
  work-page panel. Waiting-input failures show an error section above retained
  rows; archive failures list one `Workspace · filename — reason` line each.
- Pointer activation is release-gated: buttons, flat/menu rows, popover and
  dropdown triggers, breadcrumbs, checkboxes, radios, switches, segmented
  choices, and ticket-row actions show pressed feedback on mouse press and
  activate only when the left-button release lands inside the pressed shape;
  releasing outside cancels. `appClickOnRelease` gates go-gui's press-time
  `OnClick`; do not wire a new pointer control directly to a press-time action.
  Keyboard and assistive activation still run immediately. Popover triggers use
  `appPopoverTriggerHandlers` so only a real release consumes recorded press
  state and a canceled press cannot leak into later keyboard activation.
- Use the high-level button wrappers instead of restating ad hoc button
  styles: `appActionButton` for ordinary inline actions (it applies the shared
  compact padding when no deliberate footprint is set and preserves the
  caller's variant), `appPrimaryButton` for primary actions,
  `appDangerButton` for destructive actions,
  `appModalCancelButton` / `appModalCloseButton` for every modal footer cancel
  (quiet ghost style) and header close (compact default face),
  `appListRowButton` for flat list/sidebar/tree/menu rows,
  `appGhostButton` for raised quiet ghost actions (Cancel and similar),
  `appFlatButton` for other flat row/tab/menu/navigation controls, and
  `appSelectedButton` for selected clickable buttons/tabs/rows. Never pass
  `ButtonGhost` to `appActionButton`; use the explicit flat or raised ghost
  wrapper. The icon-only `appIconButton` accepts `Flat: true` **only** as a
  manual user-requested look-and-feel override that bypasses the raised shell;
  never set `Flat: true` unless the user specifically asks to override the
  look and feel, and leave a comment saying it is a manual user override. The
  ticket-sidebar collapse toggle is that requested override (`Flat: true`,
  24×24 centered chevron toggle); the navigation heading strip uses
  `appFlatButton` and has no raised shell. Use
  `appActionIconCfg` (or the primary/danger helpers) for shared 13px action
  icons matching the label ink. Default (`ButtonSecondary`) is a raised white
  control with 2px radius, a 1px light perimeter border (`torOSControlBorder`
  `#C8C8C4`), and the shared hard 2px darker right/bottom outset edge
  (`appButtonShadow` using `torOSControlOutset` `#858580`). While pressed it
  darkens, removes the outset depth, and shifts its content one pixel toward
  the bottom-right. **Ghost** buttons (`ButtonGhost` / `appGhostButton`) use
  the same raised shell and outset depth with a transparent parent-surface
  face. **Primary** actions use the light-blue face (`torOSPrimaryFace`
  `#A0CDF0`), 1px light-blue perimeter (`torOSPrimaryEdge` `#7999DA`), 2px
  dark-blue outset (`torOSPrimaryBorder` `#5668AC`), and dark ink label.
  **Danger** actions use a muted brick-red face (`torOSDangerFace` `#EDC3BA`),
  1px light-red perimeter (`torOSDangerEdge` `#CF9084`), and 2px dark-red
  outset (`torOSDangerBorder` `#8C3E34`). Primary and danger icons use the
  same dark label ink as their labels through `appButtonTextColor` /
  `appActionIconCfg`; do not recolor them blue/red. Font and geometry stay
  shared across
  variants (26–28px height, 8–10px horizontal padding, 13–14px icons, 5–6px
  icon gap). Every delete or destructive action (Delete workspace/tickets/
  Quick Requests/repositories, Remove, Discard, port stop) must use the danger
  variant (or `appDangerButton`), including delete icon buttons; do not leave
  delete/remove actions default or ghost. Flat navigation, tab, list, and menu
  rows must not use raised `ButtonGhost`: use `appFlatButton`,
  `appListRowButton`, `appMenuButton`, or `appSelectedButton` so they stay
  fill-only with no perimeter or shadow; `ButtonGhost` is now the raised quiet
  ghost shell (for example modal Cancel).
  Selected buttons, tabs, and list/tree rows on light surfaces must show one
  uniformly 2px dark `torOSAccent` outer border with the neutral
  `torOSSelectionFill` (`#CCCCC6`) fill and dark ink, with no go-gui inset
  focus outline: route through `appSelectedButton` (or `appListRowButton`,
  which selects it automatically for `AccessStateSelected`) under
  `appSelectedControlTheme` (`SizeFocusRing = 0`). `appSelectedButton` uses
  the flat control and defaults an unspecified face to `torOSSelectionFill`,
  so selected rows and nav items keep one stationary `#454541` outer edge with
  no hover/press movement; explicit caller fills are preserved. Keep the
  neutral selection fill inside that border; an inner border or thinner
  selected outer edge is a defect. Exceptions: selected ticket rows in the
  Workspace ticket list and other light list surfaces are fill-only — route
  them through `appListRowButtonHighlight` (`appSelectedFillButton`) for the
  neutral `torOSSelectionFill` fill with no selected-state border; workbench
  tabs use ghost inactive buttons and a selected tab with the shared default
  button face, 1px `torOSControlBorder`, and 2px `appButtonShadow` outset,
  with `appSelectedFillTheme` suppressing dark focus perimeters; the theme
  also clears `FocusRing` so pointer or keyboard focus never paints an outside
  dark perimeter around fill-only rows. Inside sidebars, selected rows stay
  fill-only (`torOSSidebarSelected` fill, dark ink, no selection border or
  focus perimeter via `appSidebarSelectedFillTheme`); `appListRowButton` routes
  selected rows in sidebar scope to that fill-only treatment. Exception: the
  active ticket-sidebar row uses `sidebarActiveTicketRowButton` with a
  constant `torOSNavPanel` fill in every state (no hover, press, or focus fill
  change, no own shadow, no selection border, and no focus perimeter so its
  text never shifts) plus `sidebarActiveTicketRowFrame`, which stacks two 1px
  opaque black `torOSNavRowBorder` rules over the row's top and bottom edges
  only. The rules stay inside the row bounds, scroll/clip with it, and have no
  event handlers; no left/right border, seamless rail connector, or scrollbar
  cover is allowed. The ticket-sidebar collapse toggle uses the flat
  borderless/shadowless `appIconButton{Flat: true}` override (24×24 centered
  chevron, warm-grey `torOSSidebar` strip and gutter); the navigation heading
  strip is one flat clickable `navigation-toggle` button. Neither collapse
  control paints a raised ghost/bevel shell or outset shadow.
  `torOSSidebarEdge` remains for non-row focus borders. Menu rows use fill
  alone without the selected outer edge. Use `appMenuButton` for menu rows so
  they get the TorOS pale-yellow pane with a golden hover/focus/pressed
  treatment. Never apply golden `torOSMenuHighlight` selection tints outside
  menus, popovers, dropdowns, context menus, and tooltips. All Popover menu
  triggers
  (Tools, global Create, Workspace Create, and dropdowns) use the shared
  `appPopoverMenuTrigger` helper: the same inline button face, label/icon, and
  a real SVG chevron at the trailing edge rendered through `appChevronIcon`.
  Closed chevrons point toward where the menu will open (down for below menus,
  up for the main-nav Create trigger opening above); while open they rotate
  over 160ms to point the opposite way. Do not use native `MenuButton`
  triggers; convert menus to `appPopover` with `appPopoverActionRow` rows.
  Ticket-row actions use `appPopover` with the shared `appPopoverMenuTrigger`
  in icon-only ghost mode (`HideLabel`/`HideChevron`, square hamburger sized with
  `appActionButtonHeight` to match labeled row actions and a centered icon),
  `appMenuSeparator` dividers, and muted static subtitle rows rather than a
  native `MenuButton`.
  Open-state detection goes through `appPopoverIsOpen` (checks `EffID` and
  `ResolveID`) so scoped popovers report open before their ID scope is active.
  Custom popovers use
  `appPopover`, and `ContextMenu` call sites use `appContextMenu`; all render
  under the scoped `AppMenuTheme` so menus get the yellow `torOSMenuPanel`
  fill, golden selected rows and 1px golden item rules (`appMenuSeparator` /
  `appMenuSeparatedItems`), and the hard 2px black right/bottom
  `torOSMenuShadow`. Ticket sidebar rows must use
  `appBorderlessContextMenu` (`AppBorderlessContextMenu`) instead: it is the
  same menu under `AppBorderlessContextMenuTheme = AppMenuTheme.WithBorders(false)`,
  giving the embedded content wrapper zero default container border/padding so
  the row fills it edge to edge instead of insetting by 1px. Do not make
  `AppContextMenu` borderless globally: Change Review rows depend on its 1px
  wrapper border for navigator alignment. The popup menu keeps its explicit
  `ContextMenuCfg` border in both cases. Custom popovers and dropdown panes add the 1px blue
  `torOSMenuBorder` outline. Popover/menu panes animate open over 140ms with a
  0→1 fade and 0.96→1 scale: `appPopover` keeps the go-gui host transparent,
  borderless, and unpadded under `appPopoverHostTheme`, while the animated
  inner pane owns the fill, outline, shadow, padding, and radius. Native menu
  separators share the pane
  border color, so native menus/context menus use the golden rule color as
  their border while keeping the hard black shadow. The active nav item is a
  flat, shadowless ghost button painted with the neutral `torOSSelectionFill`
  (`#CCCCC6`) selection fill, dark ink, and a uniformly 2px `torOSAccent` outer
  border; rail body uses light-grey `torOSNavPanel` (`#DDDDDD`) with dark
  `torOSRailInk` ink. Rail destination items and the top toggle render under the scoped
  `appNavigationTheme` with dark rail ink, light-grey `torOSRailHover` /
  `torOSRailPressed` hover/press tones, `ThemeCfg.SizeFocusRing = 0`, and the
  shared 2px external `torOSAccent` `FocusRing` (Spread 2, no inset ring), so
  keyboard focus never paints go-gui's hard inset label-colored selection
  border. Everywhere in the app keyboard focus uses that single outside 2px
  `#454541` accent ring plus `ColorBorderFocus = torOSAccent`; never restore
  the inset focus rectangle or a yellow focus glow. Compensate the selected
  item's 2px border with one less pixel of horizontal padding so
  selected/resting content stays on the same column. The Create action uses
  `appNavigationActionTheme` (light-grey rail palette, dark rail ink, shared
  accent FocusRing); its trigger uses the raised default shell when closed
  and turns golden with the blue menu outline and no depth while its popover
  is open. The global Create popover trigger detects open state through
  `appPopoverIsOpen` and uses the same open yellow/blue palette as dropdowns.
  The rail title strip is
  seamless: `navigation-title-bar` and `navigation-rail-top` have
  `SizeBorder: gui.NoBorder` and transparent border colors (no blue outer frame
  or grey inner bevel); the flat `navigation-toggle` heading button uses
  `gui.NewPadding(4, 9, 4, 16)` (top, right, bottom, left: 16px left, 9px
  right) so its chevron stays on the shared rail icon column alongside
  destination icons and the Create trigger, and the whole heading strip is
  clickable.
- Route every text field through `appInput` (`internal/ui/widgets/inputs.go`) so inputs stay
  white (`torOSInputFill`) everywhere, including inside sidebars, with a
  1px blue-grey outline (`torOSInputBorder` `#5668AC`), a darker recessed
  top/left border (`torOSInputRecess` `#5A5A55`), a dark focus border, and
  crisp 2px corners. Input fills stay `torOSInputFill` in every state; do not
  add hover/active/focus fill tints or restore yellow hover backgrounds. Input
  text and placeholders always resolve dark `torOSText` /
  `torOSInputPlaceholder`, while labels keep the enclosing theme color (muted
  dark ink in sidebars). Multiline inputs use the transparent
  `appInputScrollTheme` / `appSidebarInputScrollTheme` stock track plus the
  non-interactive `gui.DrawCanvas` overlay in `internal/ui/widgets/scrollbars.go`, which draws the
  TorOS track, groove, arrows, and ridged thumb from the stock scrollbar
  geometry and palette. Multiline `AccessRoleTextArea` bars in the local
  go-gui fork are laid inside the field border and stop at the other visible
  axis, so hit/drag geometry matches the overlay: the border stays visible and
  a single visible bar spans the full inner height/width instead of leaving
  the reserved opposite-axis padding as a gap. `appInput` reserves trailing
  `torOSScrollbarSize` padding on the right and bottom so text clears the
  overlay. Never restore a painted white stock input track,
  which overlays the field without overflow.
  Keep caller labels, sizing, validation, and handlers; do not call
  `gui.Input` directly for new fields. Route selects and
  comboboxes through `appSelect` / `appCombobox` (`internal/ui/widgets/icons.go`); both convert
  into the one shared `appDropdown` Popover primitive. The closed trigger
  uses the shared raised default shell (`ButtonSecondary`: white face, 1px
  `torOSControlBorder` `#C8C8C4`, 2px darker outset, 2px radius) and is the
  default variant for repository and workspace pickers; while open it turns
  golden yellow with the 1px blue `torOSMenuBorder` outline and removes its
  outset depth (`appNoShadow`). The pane is pale yellow with a 1px blue outline,
  full-width golden `appMenuSeparator` item rules, golden highlighted selected
  rows, hard 2px black right/bottom shadow, and a shared `appScrollable` option
  list with arrows. Comboboxes add a filter input above the options. The
  trigger reserves its padding, border, chevron, and row spacing, then fits
  the selected label into the remaining width with `appTruncateTextEnd` so
  overflowing text ends in an ellipsis instead of spilling past the field. Do
  not call `gui.Select` or `gui.Combobox` directly for new fields.
- Cap rectangular control corner radii at 2px: theme radii and explicit
  `gui.RadiusPx(...)` values are 2 or less, except status badges (4px),
  circular controls (`gui.Circle`), and pill-shaped tracks or controls whose
  radius is half their height. Use the TorOS-inspired
  palette: a light-grey default page/window, panel, rail, title-bar, modal,
  interior, and scrollbar-gutter background (`torOSPage` / `torOSPanel` /
  `torOSNavPanel` / `torOSTitleBarFill` / `torOSInterior` / `torOSScrollTrack`
  `#DDDDDD`), a warm-grey sidebar
  and file-pane surface (`torOSSidebar` `#C2C2BC`) with a softer seam
  (`torOSSidebarSeam` `#A8A8A1`) and dark ink (`torOSSidebarInk` `#15150F`),
  pale-yellow menus/popovers/tooltips only (`torOSMenuPanel` `#F5F0D0`) with
  golden menu states (`torOSMenuHighlight` `#EBCB71`, `torOSMenuPressed`
  `#D6AE49`), 2px warm-grey separators/borders (`torOSDivider` `#B4B4AE`,
  `SizeSeparator = 2`), white inputs and default buttons (`torOSControlWhite`),
  and neutral non-menu selections (`torOSSelectionFill` `#CCCCC6`, hover
  `#D6D6D0`, press `#BDBDB7`, border `torOSAccent`). Distinct raised surfaces
  such as sidebar panes and ticket workbench tabs carry the shared 2px border
  plus `torOSElevationShadow` shadow border; sidebar/file panes use
  `torOSSidebarSeam` as their border and never a light-grey outline. The
  navigation rail carries a single 3px opaque black right-edge shadow
  (`torOSNavRailShadow`, no blur and no second pane shadow), and ordinary
  element separation uses the 2px warm-grey border rather than dark outlines. Blue stays a small
  hardware/icon accent, never a large UI surface. Ticket status badges use
  `ticketStatusBadge`: subtle 12px labels on a light-grey `torOSPage` face
  with a 1px colored border, 4px radius, 1px vertical / 4px horizontal padding,
  and no shadow or fade. Draft `#858580` border / `#454541` ink, In progress
  `#6E8FD0` / `#273E72`, Blocked `#B87266` / `#78352D`, Done `#6F9B57` /
  `#365D26`; cancelled reuses blocked. Keep status ink at 4.5:1 contrast in
  every row state.
  Keep embedded terminals dark. Destination page headings stay on the
  light-grey page background as an inline breadcrumb trail: transparent crumbs with no
  fill, border, radius, or shadow, colored icons, subtle 1px `torOSDivider`
  slanted separators, muted ancestors, and a dark bold selected title (no
  colored title text, background band, or tint); reserve `accent.Fill` for the
  selected breadcrumb icon and filled controls, not for navigation fills.
  Markdown readers use the soft warm-grey `torOSMarkdownSurface` (`#EFECE4`).
- Apply the shared TorOS scrollbar treatment to every scrollable container by
  wrapping it with `appScrollable` (which adapts the scrollbar palette to the
  current theme's surface fill, sets `ScrollbarCfgX/Y` to the matching
  `appScrollbarStyle`/`appScrollbarDarkStyle`, keeps caller padding and spacing
  on an inner column, adds no right gutter reserve so dividers/rows reach the
  edge, hides the excluded axis, and hides bar visuals when content fits via
  `AmendLayout`). The bar overlays the surface's trailing edge and
  runs full height: a 15px `#DDDDDD` track (`torOSScrollTrack`,
  `torOSScrollbarSize`; 25% thicker than the old 12px bar) with a centered
  4px `#AAAAAA` groove (`torOSScrollGrooveWidth`) that runs **only between**
  the 20px arrow end zones — the end zones keep `#DDDDDD` track behind the
  arrows, never the groove. The 20px arrow end zones
  (`torOSScrollbarArrowSize`) draw 10px grey groove-colored arrows
  (`torOSScrollbarArrowGlyph`) with a shaft plus arrowhead (`->` / `↑` style)
  in `torOSScrollGroove`. The elevated light-blue `#A0CDF0` thumb button is
  also 15px thick with a two-tone blue edge (`#7999DA` 1px top/left, `#5668AC`
  2px right/bottom), a hard 2px right/bottom `torOSScrollThumbShadow`, and
  1px `#7999DA` ridges between 6px clear end bands
  (`torOSScrollThumbEndClearance`) repeated across the visible blue face
  (horizontal ridges on a vertical thumb, vertical ridges on a horizontal
  thumb, 2px gap) rather than three centered marks. Reserve the 20px arrow
  bands with hidden thumb padding so the visible button ends before the
  arrows and never reaches the track edge; minimum thumb size is 44px. Arrow
  strokes are 3.8px (2px thicker than the original thin glyphs) without
  enlarging the 20px end zones (10px glyph). These colors stay constant across
  hover and press so the hardware matches the reference exactly.
  The palette follows the surface fill (`appScrollbarPaletteForSurface`): any
  dark surface gets track `#4A4A46` (`torOSScrollTrackDark`), groove and arrows
  `#9A998F` (`torOSScrollGrooveDark`), and thumb `#88AECB`
  (`torOSScrollThumbDark`), so dark surfaces do not get a bright scrollbar stripe
  without a named-theme override; the light `#C2C2BC` sidebar uses the light
  palette, and theme `ScrollbarStyle` uses the same surface rule. Multiline
  `appInput` fields keep the stock scroll system for dragging/scrolling but
  paint the TorOS hardware through the non-interactive `gui.DrawCanvas` overlay
  instead of the stock track; reserve trailing input padding so text never sits
  under the overlay. Shared `appScrollable` surfaces use the same TorOS hooks
  directly; the scrollbar overlays the list's trailing edge and is painted
  after the scroll content, so it stays fully visible and flush with the panel
  inner edge. Never add an overlay that covers or hides the ticket-list
  scrollbar: the active ticket row's 1px top/bottom rules live inside the row
  and end at the scrollbar edge, leaving the scrollbar painted over them.
  `appScrollbarThumbWith`/`appScrollbarTrackWith` build the shared hook views
  for both palettes; do not add raw `Scrollable: true` containers or go-gui's
  thin default bar, and route dropdown/combobox option lists through
  `appScrollable` so their scrollbars match every other surface and full-width
  menu dividers reach the right edge.
- Every stacked list uses the shared full-width dividers in `internal/ui/widgets/components.go`:
  `appListDivider` for one rule and `appJoinListDividers` between adjacent
  items. Rules are subtle 2px `torOSRowLine`, touch both sides, and carry no
  horizontal padding or inset. `sidebarRowDivider` delegates to the shared
  helper. Menus use the golden `appMenuSeparator` rules instead.
  Menus, popovers, dropdowns, context menus, and tooltips are the only
  pale-yellow `torOSMenuPanel` surfaces, with dark `torOSMenuInk` text, golden
  hover/focus/selected rows, 1px golden `torOSMenuSeparator` item rules, and
  the hard 2px black right/bottom `torOSMenuShadow`; custom popover and
  dropdown panes carry a 1px blue `torOSMenuBorder` outline. Menus opened from
  a sidebar still use this yellow pane theme. Keep contrast at or above
  4.5:1 for menu labels and 3:1 for borders/focus.
- Render checkboxes through `appCheckbox` so they keep the TorOS hardware well:
  14px square darkened-sidebar grey `#C2C2BC` (`torOSControlWell`, same as
  `torOSSidebar`) fill, 1px blue `torOSControlBlue` (`#5668AC`) outline,
  radius 0, a 1px darker `torOSControlRecess` left/top recessed edge, and a
  crisp 2px black **X** SVG mark (`stroke-width="2"`) when selected;
  hover/press darken the well (`#B4B4AE` / `#A6A6A0`). Render radios through
  `appRadio` for the 14px recessed darkened-sidebar grey **circle** with only
  a circular 1px blue outline and circular darker left/top inset edge — never
  a square backing/border around the circle — and a black selection circle
  filling ~85% minus the 2px radius inset (`torOSRadioInnerRadiusInset`) when
  selected. Switches render through `appSwitch` as 34×20px custom rows with a
  recessed `torOSControlRecess` backing, inner pill with 1px
  `torOSControlBlue` border, the same `#C2C2BC` `torOSControlWell` off track,
  black `#000000` on track, a constant 13px `torOSControlHover` (`#F2F2ED`)
  thumb, and a 180ms track-color transition. Focus must not paint an outline
  around the switch; Space/Enter toggle it and pointer clicks activate on
  release.
  Progress bars through `appProgressBar` for the warm-grey track and light-blue
  hardware fill. Two-state exclusive scopes (Workspace ticket
  Active/Archived) use `appSegmentedControl` for the 156–176px (default
  164×28px) neutral `#DDDDDD` track with a 1px `torOSControlBorder` perimeter,
  2px inner inset, and equal no-gap hit areas; the selected half uses the
  shared white default button face with 1px `torOSControlBorder` and bold ink
  label, while the inactive half is a ghost button with regular ink and
  `torOSControlHover` hover—no blue face, recess bevel, or selection focus
  border. Labels keep their measured width in both states. Expose one named
  radio group, one Tab stop, one selected value; Left/Right and Home/End
  select and update the list, and the keyboard-focused group shows the
  external accent border.
- **Inset vs outset border rule**: inset/recessed edges are darker on the
  **left/top** only (checkbox/radio recessed well, input recess, recessed
  hardware controls) using a 1px top/left recess backing or darker left/top
  rule. Outset/raised edges are darker on the **right/bottom** only (button
  bottom shadow, hard 2px black right/bottom menu shadow, scrollbar thumb
  shadow, elevation borders). Do not put the recessed edge on all four sides
  or draw a square backing behind a circular control. Selected rows on light
  surfaces (active navigation rail items, Workspace rows, workspace picker,
  default selected controls) use the neutral `torOSSelectionFill` (`#CCCCC6`)
  with dark ink and the shared 2px dark selected outer border; selected rows
  in the Workspace ticket list use the neutral fill only
  (`appListRowButtonHighlight`) with no selected-state border. Inside
  sidebars (ticket sidebar/Quick Requests rail, Docs and Change Review
  navigators, Pull Requests left pane), selected rows use
  `torOSSidebarSelected` (`#D2D2CC`) and dark `torOSSidebarInk` with no
  selection border or focus perimeter; row dividers use `torOSSidebarRowLine`
  (`#9C9C95`), darker than the `#C2C2BC` sidebar fill. Golden selection is
  reserved for menu rows.
- Keep a ticket row's primary **Work/Resume** action inline and put secondary
  row actions (**Change label…**, **Cancel ticket**, or archived **Restore
  ticket**) in the row's hamburger `appPopover` menu (shared
  `appPopoverMenuTrigger` icon-only square ghost trigger sized with
  `appActionButtonHeight` to match labeled row actions, `appMenuSeparator`
  dividers, muted static subtitle rows). Omit unavailable
  actions and explain an active-session cancellation restriction with a muted
  `__subtitle__` menu row.
- Render repository **Tools** menus through `repoToolsPopoverWithOptions`
  entries instead of one-off rows. Use `repoToolsSectionHeading` for visible
  group titles (for example **Open in…**), `repoToolsSubtitle` only for muted
  notes/loading/empty/error messages, and `repoToolsGroupHeading` with a
  `Source` for discovered command groups. Section and group headings blend
  into the yellow menu pane (`torOSMenuPanel`), with heading semantics and no
  separate `torOSPanel` band or clickable icons. Every clickable row carries a
  black `torOSMenuInk` right-facing `play` icon (`appMenuIcon`); menu-list
  icons never use source colors. Script rows add a leading inset under
  their group heading; do not use 3×12 source bars. Keep the heading wording
  explicit about scripts vs targets so long menus stay scannable.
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
  fixed height: build them with `appInput(autoGrowMultilineInput(...))` in
  `internal/ui/widgets/modal_component.go` (`Mode: gui.InputMultiline`, `Scrollable: true`,
  `Sizing: gui.FillFit`, cleared `Height`, explicit `MinHeight`/`MaxHeight`), so
  the field starts compact, expands as wrapped text is added, and caps before
  scrolling internally. Never put an explicit `Height` on a `FillFit` multiline
  input: go-gui adds `Height` to the content height so the field grows past
  its intended size. Do not freeze modal multiline fields with `FillFixed`; it
  leaves blank space on short text and does not satisfy the grow-with-content
  behavior. Wire every workflow modal text field that submits a form through
  `modalEnterSubmit(cfg, submit)` (`internal/ui/modal_submit.go`): unmodified
  Enter runs the modal submit action, while `SubmitOnEnter` in the local
  go-gui multiline input keeps Shift+Enter inserting a newline. Apply
  `modalEnterSubmit` after `autoGrowMultilineInput` so the multiline opt-in is
  visible, and keep submit/validation guards in the submit action itself.
- Leave `gui.WindowCfg.OnEvent` nil. go-gui disables idle pointer-move handling
  whenever `OnEvent` is non-nil, so every interior pointer move resets the
  cursor to an arrow before the next frame restores the hover cursor and
  flickers over buttons and selectable text. Keep app custom controls
  (`appCheckbox`, `appRadio`, `appSwitch`) on a static `gui.HoverStyle` cursor
  plus a hover fill read from `ctx.Window.IsHovered(ctx.EffID(id))` in
  `AmendLayout`, and breadcrumbs on static
  `gui.HoverStyle{Color: torOSHover, Cursor: gui.CursorPointingHand}`, so
  interior moves stay idle. Keep the local go-gui fork's `hoverStatic: true`
  deviation on the stock Input field
  (`third_party/go-gui/gui/view_input.go`); moving inside a modal input must
  keep the I-beam cursor without a pre-frame reset. Deliver app
  fallback keyboard behavior through guarded, non-global `gui.Command`s
  registered in `window_commands.go` (`registerAppWindowCommands`), not a
  window event handler. When adding an unhandled-key fallback, register a
  command with a `CanExecute` guard; if a dependency offers an
  `OnEvent`-chaining option (for example go-term's standalone mode), keep it
  disabled so it cannot re-introduce the handler.
- Labels inside clickable go-gui controls (buttons, menu items, tabs, select
  options) are painted by the widget and are not selectable/copyable in the
  pinned go-gui version. Do not try to force selection there; document the
  limitation when a user expects to copy a control label. Put copyable values
  in adjacent static text instead.
- Tooltips route through `appTooltip` or `wrappedWithTooltip` (never call
  `gui.WithTooltip` directly): `appTooltip` scopes the card to the yellow
  `torOSMenuPanel` menu background, dark ink, and menu shadow, while the card
  still caps at 300px and wraps at word boundaries. Format long comma-separated
  or unbroken values with visible spaces (for example `", "` and spaced ranges)
  before passing them as tooltip text, and verify the card fits; do not rely on
  a single unspaced token run or add zero-width break characters.
- Give icon-only controls and compact toolbar actions a hover tooltip matching
  their action, without replacing their `A11YLabel`. The Workspaces toolbar
  actions use `wrappedWithTooltip` and the Ports reset action uses `appTooltip`;
  destination rail items, the Create trigger, and the rail collapse/expand
  toggle intentionally have no tooltip.
- Prefer inspecting layout via the F12 inspector or a headless `TestRender`
  layout tree; use screenshots sparingly for native appearance questions.
