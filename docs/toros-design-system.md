# TorOS design system

The Go Project Manager UI uses a TorOS-inspired desktop look: light-grey work
surfaces and persistent ticket sidebar, slightly darker warm-grey sidebars and
file panes (`#C2C2BC`), pale-yellow menus, neutral light-surface selection and
lighter neutral-grey sidebar selection, crisp hardware controls, and strong
borders/elevation between distinct features. Inputs and default buttons stay
white. The reference is a visual guide, not a copied asset set.

Source of truth: `project-manager-go/internal/ui/widgets/theme.go` holds the palette and
shadow tokens; `components.go`, `buttons.go`, `toros_controls.go`, `menus.go`,
`icons.go`, `inputs.go`, `scrollbars.go`, `second_sidebar.go`, and `page_layout.go`
in `internal/ui/widgets/` hold the shared wrappers and geometry, while
`internal/ui/navigation.go` and `internal/ui/sidebar.go` hold the app navigation
and ticket sidebar.

## Palette

| Role | Token | Value |
| --- | --- | --- |
| Default page/window surface | `torOSPage` | `#DDDDDD` |
| Sidebar, file pane | `torOSSidebar` | `#C2C2BC` |
| Menu/popover/tooltip pane | `torOSMenuPanel` | `#F5F0D0` |
| Active ticket sidebar row fill | `torOSNavPanel` | `#DDDDDD` |
| Ticket sidebar seam | `torOSSidebarSeam` | `#A8A8A1` |
| Light-surface selected fill / hover / press | `torOSSelectionFill` / `torOSSelectionHover` / `torOSSelectionPressed` | `#CCCCC6` / `#D6D6D0` / `#BDBDB7` |
| Light-surface selected edge | `torOSSelectionBorder` | `#454541` (`torOSAccent`) |
| Sidebar ink / muted ink | `torOSSidebarInk` / `torOSSidebarMutedInk` | `#15150F` / `#383832` |
| Sidebar hover / press overlays | `torOSSidebarHover` / `torOSSidebarPressed` | `rgba(21,21,15,20)` / `rgba(21,21,15,42)` |
| Sidebar selected / hover / press | `torOSSidebarSelected` / `torOSSidebarSelectedHover` / `torOSSidebarSelectedPress` | `#D2D2CC` / `#DCDCD6` / `#C6C6C0` |
| Sidebar focus edge | `torOSSidebarEdge` | `#454541` |
| Sidebar row / tree rules | `torOSSidebarRowLine` / `torOSSidebarTreeLine` | `#9C9C95` / `rgba(21,21,15,40)` |
| Sidebar icon accents | `torOSSidebarIcon*` | `#8A5F12` folder, `#3F559C` blue, `#3E6E22` green, `#7A4C12` amber, `#5548A8` lavender, `#2E6F77` cyan, `#8C3E34` red, `#6B2F8A` purple |
| Control / input recessed edge | `torOSControlRecess` / `torOSInputRecess` | `#7F7F7A` / `#5A5A55` |
| Markdown reading surface | `torOSMarkdownSurface` | `#EFECE4` |
| Raised panel band | `torOSPanel` | `#DDDDDD` |
| Inset tab | `torOSInterior` | `#DDDDDD` |
| Control well (switch/checkbox/radio) | `torOSControlWell` | `#C2C2BC` (same as sidebar; hover `#B4B4AE`, press `#A6A6A0`) |
| Separators / framed-pane border | `torOSDivider` | `#B4B4AE` |
| Progress-bar track | `torOSProgressTrack` | `#B4B4AE` (`torOSDivider`) |
| Window title-bar face / scrollbar gutter | `torOSTitleBarFill` / `torOSScrollTrack` | `#DDDDDD` |
| Dark-surface scrollbar track / groove / thumb | `torOSScrollTrackDark` / `torOSScrollGrooveDark` / `torOSScrollThumbDark` | `#4A4A46` / `#9A998F` / `#88AECB` |
| Menu hover / selected row | `torOSMenuHighlight` | `#EBCB71` |
| Menu press | `torOSMenuPressed` | `#D6AE49` |
| Input face | `torOSInputFill` | `#FFFFFF` |
| Primary ink | `torOSText` / `torOSMenuInk` | `#15150F` |
| Dark accent and focus border | `torOSAccent` | `#454541` |
| Hardware blue (outlines, icons, menus) | `torOSBlue` | `#5668AC` |
| Error / danger outline | `torOSRed` | `#8C3E34` |
| Primary face / outline | `torOSPrimaryFace` / `torOSPrimaryBorder` | `#A0CDF0` / `#5668AC` |
| Danger face / outline | `torOSDangerFace` / `torOSDangerBorder` | `#EDC3BA` / `#8C3E34` |
| Attention alert fill / outline | `torOSAlertWarningFill` / `torOSAlertWarningBorder` | `#EAD3A2` / `#905F25` (`torOSOchre`) |
| Error alert fill / outline | `torOSAlertErrorFill` / `torOSAlertErrorBorder` | `#EDC3BA` (`torOSDangerFace`) / `#8C3E34` (`torOSRed`) |
| Success | `torOSGreen` | `#68A941` |
| Warning | `torOSOchre` | `#905F25` |
| Destination accents | Lavender / Cyan / Purple | `#7C70DA` / `#7ABFC7` / `#8D47B3` |
| Folder icon accent | `torOSIconFolder` | `#C18A1C` |

Blue is a small hardware/icon/menu-outline accent, never a large working
surface. Embedded terminals stay dark and do not follow the light palette.
Menus, popovers, dropdowns, context menus, and tooltips are the only
pale-yellow (`#F5F0D0`) surfaces and the only controls with golden
hover/selected states (`torOSMenuHighlight` / `torOSMenuPressed`). Non-menu
selections on light surfaces use neutral grey fills and dark ink; selections
inside sidebars use a fill-only lighter neutral grey fill with dark ink and
no selection border.

## Elevation and separation

- **Distinct features** (framed sidebar/file panes, workbench strip, floating
  panes) separate with the shared
  `torOSElevationShadow` (2px right/down, black at 25% alpha) plus their own
  2px border where applicable: `torOSDivider` (`#B4B4AE`) on light panes and
  `torOSSidebarSeam` (`#A8A8A1`) on sidebar/file panes so the warm-grey
  sidebars never receive a light outline. Do not rely on loose outer margins
  to separate panes.
- **Within a feature**, use the 2px warm-grey separator (`torOSDivider`,
  `SizeSeparator = 2`). Every list routes inter-item rules through the shared
  full-width `appListDivider` / `appJoinListDividers` helpers in `internal/ui/widgets/components.go`:
  subtle 2px `torOSRowLine` rules that touch both sides with no horizontal
  padding or inset.
- **Menu panes** use the hard `torOSMenuShadow` (2px right/down, opaque black,
  no blur) as a crisp hardware edge rather than a soft glow. Custom popovers
  and dropdown panes add a 1px blue `torOSMenuBorder` outline.
- **Radii** are capped at 2px for rectangular controls (`Radius`, `RadiusSmall`,
  `RadiusMedium`, `RadiusLarge`, and explicit `gui.RadiusPx(...)`). Exceptions
  are status badges (4px), circular controls (`gui.Circle`), and pill-shaped
  tracks or controls whose radius is half their height. Checkbox wells are
  square.

## Ticket sidebar and second sidebars

- The persistent 280px ticket sidebar replaces the removed navigation rail.
  Its outer `ticket-sidebar` column is an unframed `torOSSidebarSeam`
  (`#A8A8A1`) seam with zero padding and 6px spacing around three framed panes
  (2px border plus `torOSElevationShadow`): top (`ticket-sidebar-top`) on the
  former navigation sidebar's light-grey `torOSPage` (`#DDDDDD`) background,
  holding the Tickets/QRs segmented control, a full-width `torOSSidebarRowLine`
  divider, the full-width labeled **Create…** popover trigger, the full-width
  default destination button **All Quick Requests** directly below Create in
  QRs mode only; the mode-selected warm-grey `torOSSidebar` (`#C2C2BC`) middle list
  filling remaining height; and the bottom `ticket-sidebar-destinations` pane
  on a light-grey `torOSPage` background behind its buttons.
  Tickets mode's top pane has no mode destination button (there is no **All
  Tickets** button), so the top pane height legitimately differs by mode while
  the bottom destinations stay anchored. The sidebar segmented control uses the
  shared segmented control styling: a 28px `torOSPage` track with a 1px
  `torOSControlBorder` perimeter, 2px radius, white raised selected segment,
  and flat transparent inactive segments with light-control hover/press.
  Bottom destinations use two rows: full-width **Workspaces** above one compact
  line of **Ports**, **Repos**, and the icon-only **Settings** gear (a 26×26
  square sized to its centered black `torOSSidebarInk` gear, with no visible
  text and accessible label **Settings**). Destinations use the default raised
  button variant: white face, 1px `torOSControlBorder`, 2px outset shadow, and
  `torOSControlHover` / `torOSActive` hover/press. Active destinations keep the
  default face with dark bold ink and a uniformly 2px dark `torOSAccent` outer
  border. Destination accents color their icons. Sidebar destinations and
  Create have no hover tooltips. There is no collapse toggle or gutter.
- Build every sidebar widget inside the scoped `appSidebarTheme` so
  factory-resolved ink, hover, selection, icon, and badge colors resolve
  against the warm-grey ground.
- Keep Workspace group labels non-clickable and muted dark ink. Selected
  Workspace and ticket sidebar rows use the lighter neutral-grey
  `torOSSidebarSelected` (`#D2D2CC`) fill and dark `torOSSidebarInk` text with
  no selection border or focus perimeter; text and icons do not move when
  selection changes. Sidebar rows and tree guides use `torOSSidebarRowLine`
  (`#9C9C95`, darker than the `#C2C2BC` sidebar fill) / `torOSSidebarTreeLine`;
  decorative sidebar icons and readable badges use the `torOSSidebarIcon*`
  accents. Inputs inside sidebars stay white with dark text/placeholder ink and
  muted labels. Menus opened from a sidebar keep the pale-yellow menu pane and
  dark menu ink.
- Shared second-sidebar geometry: **no outer page frame**, 280px sidebar,
  8px internal pane padding, **no gap** between sidebar and content, and
  full-bleed pane wrappers so scrollbars sit flush at the pane edge. Distinct
  panes separate by their own 2px border (`torOSSidebarSeam` on
  sidebar/file panes) and elevation shadow.
- Change Review and Docs file navigators, the Pull Requests workspace pane,
  and the Quick Requests sidebar pane use the same warm-grey framed pane
  treatment. Workspaces, Pull Requests, and Tickets share the same geometry
  through `internal/ui/widgets/second_sidebar.go`; the persistent sidebar sits
  beside them as the app-wide shell column.

## Page layout and density

- Pages sit on the light-grey `torOSPage` (`#DDDDDD`) background. Page headings use the shared
  `pageHeadingFrame` (8px top/side inset, zero bottom inset) and a consistent
  28px light-grey `torOSPage` heading bar (2px radius, no border) aligned with
  the sidebar switcher in the right content column. In a 1100×720 ticket-view
  window the bar is x=291 y=11 w=798 h=28 with heading content around x=296,
  vertically centered. Inside it, render an inline breadcrumb trail: transparent
  crumbs with no fill, border, radius, or shadow; small colored icons; subtle
  1px light-grey slanted separators (`torOSDivider`); muted ancestors; and a
  dark bold selected title with the destination-accent icon. Crumbs read as
  page context, not raised tabs or buttons. There is no far-left heading marker.
  Preserve every page heading, including the Workspaces title **Workspaces**
  and **Workspaces / Pull requests**.
- Keep the masthead's empty right side empty: do not add ribbing, stripes,
  rails, or other decoration to the right of the breadcrumb trail. The heading
  bar stays a plain light-grey `torOSPage` fill with only the inline crumbs.
- Page headings sit in the right content column beside the persistent ticket
  sidebar. Keep ancestor crumbs clickable: **Tickets** returns to the
  Workspace browser; **Workspaces** opens the Workspaces destination. Neither
  closes the active session. Pull Requests under Workspaces uses
  `Workspaces / Pull requests` and `Workspaces / Pull requests / Pull request
  review` with clickable ancestors.
- Keep page bodies flush right/bottom. Apply insets **once**, inside the
  component that owns the content. Do not stack pane, scroll and row padding.

| Region | Content inset |
| --- | --- |
| Outer pane, terminal, list backgrounds, highlights and dividers | 0px; span the available width |
| Borderless `pageActionBar` | At body origin, 32px minimum height; center controls vertically, 8px each side |
| Text, forms, loading, empty and error messages | 8px all sides; use 12px where aligning with a wider row inset |
| Sidebar | 8px for group labels and empty text; 16–18px **total** leading inset for ticket rows |
| Main ticket rows | 12px each side, 8px top/bottom; wrap titles above metadata |

### Recent tickets and status labels

- Align the **Recent tickets** heading, empty message and row content at 12px
  from the pane's inner edge. Use the same trailing inset for **Browse
  Workspaces**. Keep **Refresh** and **Browse Workspaces** in the toolbar.
  Offer primary **Create ticket** below a genuine empty message; show load
  errors separately. Keep **Open** (details) and **Resume** (recorded session)
  explicit where applicable.
- Below the bold title, align Workspace, status and modified time with 6–8px
  gaps. Use a subtle 12px status badge: light-grey `torOSPage` face, 1px
  colored border, 4px radius, and 1px vertical / 4px horizontal padding. Keep labels
  readable (at least 4.5:1 contrast) in every row state; never fade the label
  or use a button shadow.

| Ticket status | 1px border | Ink |
| --- | --- | --- |
| Draft | `#858580` | `#454541` |
| In progress | `#6E8FD0` | `#273E72` |
| Blocked | `#B87266` | `#78352D` |
| Done | `#6F9B57` | `#365D26` |

Cancelled reuses the blocked border and ink on the same light-grey face.

## Buttons and action hierarchy

Share one raised shell across `appActionButton`, semantic variants, icon
buttons, modal actions, menu triggers and dropdowns. Wrappers supply content,
variant and behavior; only the shell paints the frame. Use 26–28px height,
8–10px horizontal padding, 1–2px corners, `#15150F` labels, 13–14px icons
and a 5–6px icon gap. Give icon-only actions accessible names.

- **Icon ink:** button icons match the dark `#15150F` label ink whenever the
  button uses a non-default variant (ghost, primary, danger) or puts text
  beside the icon (`appButtonTextColor`, `appActionIconCfg`). Only an
  icon-only default (`ButtonSecondary`) button keeps its icon at 75% opacity
  through `appButtonIconColor`. Primary and danger buttons keep dark ink
  labels and icons rather than recoloring them blue/red.

| Variant | Face | 1px perimeter | 2px outset (right/bottom only) |
| --- | --- | --- | --- |
| Default (`ButtonSecondary`) | `#FFFFFF` | `#C8C8C4` | `#858580` |
| Ghost (`appGhostButton`) | Parent surface | `#C8C8C4` | `#858580` |
| Primary (`appPrimaryButton`) | `#A0CDF0` | `#7999DA` | `#5668AC` |
| Danger (`appDangerButton`) | `#EDC3BA` | `#CF9084` | `#8C3E34` |

- Use primary for **Create ticket** and form confirmation, danger for Delete,
  Remove, Discard and Stop (including icons), ghost for quiet actions such as
  Cancel, and default for ordinary tools. Sidebar bottom destination buttons are
  standard default-variant raised buttons; the sidebar Create trigger is a
  raised labeled popover trigger. Recessed controls reverse the lighting: dark
  top/left only.
- **Hover:** change only the face (`#F2F2ED` neutral, lighter blue/red for
  semantic actions). **Press:** remove outset depth, darken the face and move
  content 1px down/right within a fixed footprint. **Disabled:** mute ink and
  remove depth and interaction feedback.
- **Keyboard focus:** one visible 2px external `#454541` ring, with a 1px gap
  where space permits. Never paint an inset focus rectangle or inner border.
- **Pointer activation:** buttons, flat/menu rows, popover and dropdown
  triggers, breadcrumbs, checkboxes, radios, switches, segmented choices, and
  ticket-row actions activate on left-button release inside the pressed
  control, not on press. Show the pressed state while held; releasing outside
  cancels the action. Keyboard and assistive activation still run immediately.
  Route new pointer controls through the shared wrappers or
  `appClickOnRelease`; do not fire actions directly from press-time `OnClick`.
- **Flat controls:** use dedicated row, tab, menu, and sidebar treatments,
  never ghost action shells. `appListRowButton` keeps lists and trees flat. For
  selected rows on light surfaces, `appSelectedButton` draws one uniform 2px
  `#454541` outer edge with the neutral `torOSSelectionFill` (`#CCCCC6`) fill
  and dark ink; reserve the edge inside the footprint so labels stay put.
  Sidebar bottom destination buttons instead use the default raised white
  variant (selected keeps dark bold ink and a 2px dark outer border with the
  standard default hover/press palette). Selected ticket rows in the Workspace ticket list and other
  light list surfaces use `appListRowButtonHighlight` / `appSelectedFillButton`
  for the neutral grey fill only, with no selected-state border;
  `appSelectedFillTheme` also disables the outside focus ring so clicking or
  focusing those controls never draws a dark perimeter around the fill.
  Selected rows inside sidebars use a lighter neutral grey
  `torOSSidebarSelected` fill, dark ink, and no selection border or focus
  perimeter (`appSidebarSelectedFillTheme`); `torOSSidebarEdge` remains
  available for focus borders on non-row sidebar controls. Workbench tabs use
  the shared default-button face with a 1px `torOSControlBorder` and 2px
  outset (see below). Menu rows keep fill alone. Non-menu surfaces must never
  use golden `torOSMenuHighlight` selection tints.

### Ticket workbench tabs

- Put ticket workbench tabs and Workspaces/Pull requests tabs in one shallow
  `torOSSidebar` (`#C2C2BC`) strip with a 1px `torOSSidebarRowLine` perimeter
  and no layered recess, matching the ticket sidebar. Center 28px tabs and
  toolbar controls on the same line. Wrap whole tabs at narrow widths.
- Inactive tabs are flat ghost buttons with regular weight, `torOSSidebarHover`
  hover, and `torOSSidebarPressed` fill feedback. Raise only the selected tab:
  shared white default-button face, 1px `torOSControlBorder`, hard 2px
  `#858580` right/bottom outset shadow, and bold label—never a dark focus or
  selection border. Size for the bold label in both states. Keep a 20–24px
  close target inside each closeable tab, separate from activation. Closing an
  inactive terminal must not select it. Ticket, Change Review and Docs have no
  close target.
- Keep **New terminal** on the left, **Restart** (when available) and **Tools**
  on the right. Use tooltips and accessible names to distinguish New terminal
  from global Create and Restart from list Refresh. The dark terminal fills
  the remaining area to the right and bottom edges.

## Alerts

Top-of-content alerts use the shared `appAlertBanner` component in `internal/ui/widgets/alerts.go`
and stay as separate stacked strips in the content column:

- **Attention** (waiting-for-input rows) uses the warm ochre
  `torOSAlertWarningFill` fill and `torOSAlertWarningBorder` (`torOSOchre`)
  2px outline with a leading `caution` icon. **Error** (preference load/save,
  archive failure, waiting-input check failure) uses the brick-red
  `torOSAlertErrorFill` (`torOSDangerFace`) and `torOSAlertErrorBorder`
  (`torOSRed`) outline with a leading `circleX` icon. Both keep dark
  `torOSText` ink and dark `torOSMuted` secondary text at 4.5:1 or better.
  Do not use `torOSMenuPanel` for alerts; pale yellow stays menu-only.
- Each strip fills the content width with 8px vertical and 12px horizontal
  padding, a bold title, optional wrapped detail text, and optional rows.
  Every top alert carries a shared close **X** in the top-right: a 24px ghost
  icon button with a 14px `close` icon, matching the modal header close
  footprint and labelled **Dismiss alert**.
- Waiting-for-input rows are static layouts with the human session title,
  muted context (`Workspace name`, `Quick Request`, or the session ID for an
  unowned session under **Untitled session**), and an explicit raised
  **Open session** action button. Do not make the row itself a button or repeat
  the request kinds and IDs in the top strip; keep those details in the
  work-page panel.
- When a waiting-input check fails, render an error-severity section
  (**Can't check which sessions need input** plus the error detail) above any
  retained attention rows; show only the error alert when no rows are retained.
  Archive failures list one line per failure as
  `Workspace · filename — reason` with short reasons for known collision and
  concurrent-edit failures.

## Inputs and dropdowns

- Route text fields through `appInput`: white (`torOSInputFill`) face
  everywhere, including inside sidebars, 1px blue-grey `torOSInputBorder`
  outline (`#5668AC`), darker recessed top/left border (`torOSInputRecess`),
  dark `torOSAccent` focus border, 2px corners. Input fills stay
  `torOSInputFill` across hover, press, and focus; no yellow or white hover
  tint is shown. Inputs use dark ink and placeholder roles in every scope;
  inside sidebars `appInput` explicitly forces `torOSText` and
  `torOSInputPlaceholder`, while labels keep their enclosing theme color
  (muted dark ink in sidebars). Multiline inputs use transparent
  `appInputScrollTheme` / `appSidebarInputScrollTheme` stock tracks plus a
  non-interactive `gui.DrawCanvas` TorOS scrollbar overlay; the local go-gui
  fork fits textarea hit geometry and drawing inside the input border
  (single-axis tracks span the full inner edge), and trailing
  `torOSScrollbarSize` padding keeps text clear of the bar.
- Route selects/comboboxes through `appSelect` / `appCombobox` and the shared
  `appDropdown` popover. Repository and Workspace pickers use the default
  raised trigger and menu states below. Keep any filter above the scrolling
  `appScrollable` options. When the selected label overflows the trigger,
  truncate it with an ellipsis before the chevron (`appTruncateTextEnd`) so
  long labels such as the default model name never spill into adjacent
  controls. Do not call `gui.Select` or `gui.Combobox` directly.

### Segmented controls

- Workspace ticket Active/Archived uses one 164×28px segmented control
  (156–176px wide as needed) on a plain `#DDDDDD` neutral track with a 1px
  `torOSControlBorder` perimeter. Inset the two equal hit areas 2px total from
  the outer bounds (80×24px each at 164px). No gap, recess, blue face, or
  separate button frames. The sidebar Tickets/QRs switcher uses this same
  shared control and styling (`AppSegmentedControlConfig` with `Fill: true` and
  explicit `Background: torOSPage`, 28px track height `AppSegmentedControlHeight`,
  `FillFixed` sizing so the 1px border keeps the outer track at 28px; zero
  `Background` defaults to `TorOSPage`), not a sidebar-specific two-tone
  treatment.
- Only the selected half uses the shared white default button face, 1px
  `torOSControlBorder`, and bold `#15150F` label. The other half stays a ghost
  button with regular dark text and `torOSControlHover` hover (and
  `torOSActive` press). Selection never shifts labels, resizes the track, or
  adds a dark focus border.
- Expose one named single-choice group, one Tab stop and one selected value.
  Click either half or use Left/Right to select and update the list. Restore
  each scope's own sort when switching back.

## Menus, popovers, and context menus

- All menus, popovers, dropdowns, context menus, and tooltips use `#F5F0D0`,
  dark `torOSMenuInk` and a hard 2px black shadow right/bottom. Menu items are
  flat, full-width rows: `#EBCB71` on hover, keyboard focus or selection,
  `#D6AE49` on press. Menus opened from a sidebar still use this
  pale-yellow menu theme and dark ink, never the sidebar palette.
- Use `appPopover` + `appPopoverMenuTrigger` with a 1px blue pane outline.
  Menu-button chevrons are real SVG chevrons animated by `appChevronIcon`:
  closed, they point toward where the menu will open (down for Tools,
  Workspace Create and dropdowns; up for global Create); while open, they
  rotate over 160ms to point the opposite way. Ticket-row actions use
  `appPopover` with the shared `appPopoverMenuTrigger` in icon-only ghost mode
  (`HideLabel`/`HideChevron`, square hamburger sized to the active labeled-action
  height and centered icon), `appMenuSeparator` dividers,
  and muted static subtitle rows, not a native `MenuButton`. All
  triggers share the raised default shell when closed; when open, reduce depth
  and replace the perimeter with a 1px `#5668AC` outline around a golden
  `#EBCB71` face. Do not add a second frame.
- Popover and menu panes animate open over 140ms with a 0→1 fade and
  0.96→1 scale. `appPopover` keeps the go-gui Popover host transparent,
  borderless, and unpadded under `appPopoverHostTheme`; the animated inner
  pane owns the yellow fill, blue outline, hard shadow, padding, and radius.
- Menu-list icons are always black `torOSMenuInk`, independent of row text or
  action semantics (`appMenuIcon` / `appMenuIconColor`). `appMenuButton`,
  dropdown options, and Tools rows all force this ink; never color icons by
  source group or action variant.
- **Tools menus** render through `repoToolsPopoverWithOptions`. Section and
  group headings blend into the yellow menu pane (`torOSMenuPanel`) instead of
  drawing a near-white band. Every clickable row carries a black
  `torOSMenuInk` right-facing play icon; script rows carry a leading inset
  under their group heading. Do not use 3×12 source bars.
- Insert `appMenuSeparator()` between adjacent custom popover items and
  `appMenuSeparatedItems(...)` for native menu item lists so items have the
  1px golden `#EBCB71` rule. Native go-gui menu separators share the pane
  border color, so native menus and context menus (`appContextMenu`) use the
  golden rule color as their border; their pane still carries the hard black
  right/bottom edge.
- Place global Create in the sidebar's Create block below the Tickets/QRs
  switcher and full-width divider as a full-width labeled raised popover
  trigger; use the shared 232px popover width and open below with a downward
  chevron. Preserve the current destination during creation. Escape
  dismisses the topmost menu or dialog and restores focus to its invoking
  control.

## Modals

- Modal frames open with a 180ms 0→1 fade and 0.96→1 scale
  (`appModalViewWithMotion`). Keep the outer go-gui `DialogCfg` transparent,
  borderless, unpadded, and square under the curtain; the animated modal root
  paints the `torOSPage` (`#DDDDDD`) fill, 1px `#B4B4AE` border, and 2px corners.
- Use `torOSPage` (`#DDDDDD`) for the body, pinned top/bottom regions, title
  bar, and footer with 12px content insets and 2px `torOSDivider` separators,
  with no dialog drop shadow; inputs inside modals stay white. Dim
  the window behind the dialog with the dark olive `torOSModalCurtain` scrim
  (`rgba(21,21,15,192)`, 75% opacity); the scrim separates the dialog instead of a shadow.
  Use `appModalCloseButton` (24×24px default) and `appModalCancelButton`
  (ghost). Keep header and footer fixed on resize.
- Wizard steps use the shared `wizardStepBreadcrumb` row rather than a
  circular stepper: previous steps are clickable and navigate back, completed
  steps show `checkmark-o` before their label, future steps use plain unbolded
  muted text, and the active step uses a light-blue badge.
- Workflow modals containing inputs open through `openInputModal` and do not
  dismiss when clicking outside the dialog; modal footer action buttons omit
  checkmark icons.
- In **Choose a Workspace** (600px wide where space permits), pin the 28px
  white filter above the scrolling results. Use 36–40px flat rows. Highlight
  the entire current result with the neutral `torOSSelectionFill` (`#CCCCC6`)
  and one 2px `#454541` outer edge, not a golden menu tint. Focus the filter on
  open; Up/Down move the highlight, Enter chooses it.
- In **Create ticket**, keep steps, Workspace and errors above the scrolling
  form and **Create and start work** pinned above the footer.

## Checkboxes, radios, switches, and progress bars

- `appCheckbox`: 14px square darkened-sidebar grey `#C2C2BC`
  (`torOSControlWell`) well with a darker recessed left/top edge, 1px blue
  `#5668AC` outline, crisp 2px black **X** SVG mark (`stroke-width="2"`) when
  selected, radius 0. Hover/press darken the grey well (`#B4B4AE` / `#A6A6A0`).
- `appRadio`: 14px recessed darkened-sidebar grey `#C2C2BC` **circle** with
  only a circular 1px blue outline and a circular darker left/top inset edge
  (no square backing or square border around the well). The black selection
  circle fills ~85% of the control minus a 2px radius inset
  (`torOSRadioInnerRadiusInset`) when selected. Hover/press darken the well
  (`#B4B4AE` / `#A6A6A0`). Checkboxes keep their square well; the radio recess
  backing is a `gui.Circle`.
- `appSwitch`: 34×20px custom row with a recessed `torOSControlRecess` backing
  and an inner pill carrying a 1px blue `torOSControlBlue` outline. The track
  is the same darkened-sidebar grey `torOSControlWell` (`#C2C2BC`) when off
  (hover `#B4B4AE`, press `#A6A6A0`) and black `#000000` when on; the 13px
  thumb uses the warm light
  `torOSControlHover` (`#F2F2ED`) in both states. Animate the track color over
  180ms when the state changes. Focus never draws a black or outer outline
  around the switch; Space and Enter toggle it, and pointer activation waits
  for release.
- `appProgressBar`: 8px-high warm-grey `#B4B4AE` track with light-blue `#A0CDF0`
  square hardware fill (max radius 1px).

## Icons

- Use shared SVGs from `appIconPaths`/`appIconCfg`/`appIcon`; never ad-hoc text
  glyphs or platform symbols.
- Button icons are dark `#15150F` label ink whenever the button is not the
  default (`ButtonSecondary`) variant or has text beside the icon; icons match
  the label (`appButtonTextColor`, `appActionIconCfg`). Only an icon-only
  default button keeps its icon at 75% opacity (`appButtonIconColor`).
- Every menu-list icon is black `torOSMenuInk` (`appMenuIcon` /
  `appMenuIconColor`), including dropdown options, `appMenuButton` icons, and
  Tools play icons; never tint menu-list icons by row state or source.
- Decorative/non-button icons use `appDecorativeIcon` /
  `appDecorativeIconColor` for the colorful hardware palette: golden folders,
  blue files/tickets/refresh/plus, green terminal/check, lavender branches,
  cyan ports, ochre list/caution/pause, red trash/errors, purple pencil;
  structural chevrons stay muted. Inside the sidebar scope, icons and
  semantic badges resolve the darkened `torOSSidebarIcon*` accents so they
  stay readable on `#C2C2BC`; raised default/primary/danger buttons and menu
  icons keep their own light-shell or menu ink.

## Scrollbars

Keep the distinctive TorOS scrollbar on every scrollable surface via
`appScrollable`:

- Flush 15px `#DDDDDD` track (`torOSScrollTrack`, `torOSScrollbarSize` is
  15px, 25% thicker than the former 12px bar) with a centered 4px `#AAAAAA`
  groove (`torOSScrollGrooveWidth`) that runs **only between** the 20px arrow
  end zones. Do not let the groove extend into or behind the arrows: the end
  zones keep the `#DDDDDD` track behind their arrows.
- Square `#A0CDF0` thumb, 15px thick and at least 44px long. Use a 1px
  `#7999DA` top/left edge, 2px `#5668AC` right/bottom edge and a hard 2px
  right/bottom `torOSScrollThumbShadow`. Keep the thumb clear of both arrows.
- Leave **6px of plain blue face at each end** along the scroll axis. Between
  those clearances draw 1px `#7999DA` ridges with 2px gaps perpendicular to
  that axis. Rotate the geometry for horizontal bars.
- Center 10px `#AAAAAA` arrows in the `#DDDDDD` 20px end zones. Thicken both
  shafts and arrowhead strokes by 2px over the original thin glyphs without
  enlarging the end zones. Use the same geometry in dropdown lists.
- The scrollbar hardware adapts to the surface behind it
  (`appScrollbarPaletteForSurface`): light surfaces get the `#DDDDDD` track,
  `#AAAAAA` groove/arrows, and `#A0CDF0` thumb above; dark surfaces get track
  `#4A4A46`, groove and arrows `#9A998F`, and thumb `#88AECB` (with the shared
  blue outline and ridges), so the bar recedes into any dark surface instead of
  forming a light stripe. Theme scrollbar tracks use the same surface rule;
  the `#C2C2BC` sidebar is light enough to take the light palette. Multiline
  `appInput` fields keep the stock scroll system for interaction but hide its
  track with `appInputScrollTheme` and paint the same TorOS track, groove,
  arrows, and ridged thumb through a non-interactive `gui.DrawCanvas` overlay,
  reserving right/bottom padding so the overlay never covers text.
- Scrollbars overlay the trailing edge with no reserved gutter, so list
  dividers, row highlights, and dropdown rules reach the right edge. Colors
  stay constant across hover/press; idle bars hide when content fits; excluded
  axes are hidden without leaving a blank track. Never add a raw
  `Scrollable: true` container; route through `appScrollable` so page lists,
  dialogs, and dropdowns cannot drift.

## Markdown reading surfaces

Markdown readers such as the ticket reader, work ticket view, Docs content,
and generated batch-ticket detail use the soft warm-grey
`torOSMarkdownSurface` (`#EFECE4`) behind their prose instead of the
`#DDDDDD` page surface.

## Typography and wording

Keep text roles consistent with the theme: primary dark ink for body and
selected titles, muted ancestors/labels, red errors, green success, ochre
warnings, and 13px bold selected breadcrumbs. Avoid color-coded destination
title text; destination color belongs on the selected breadcrumb icon,
destination icons, and filled controls. Tooltips route through
`appTooltip` / `wrappedWithTooltip`, which scope the card to the yellow
`torOSMenuPanel` menu background with dark ink and the menu shadow; do not call
`gui.WithTooltip` directly. Labels inside clickable controls remain
non-selectable in the pinned go-gui version.
