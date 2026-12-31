# TorOS design system

The Go Project Manager UI uses a TorOS-inspired desktop look: white work
surfaces, a pure-white main navigation rail, pale-yellow sidebars and menus,
light-grey window chrome, golden selection, crisp hardware controls, and strong
borders/elevation between distinct features. The reference is a visual guide,
not a copied asset set.

Source of truth: `project-manager-go/internal/ui/theme.go` holds the palette and
shadow tokens; `components.go`, `buttons.go`, `toros_controls.go`, `menus.go`,
`icons.go`, `inputs.go`, `scrollbars.go`, `navigation.go`, `sidebar.go`,
`second_sidebar.go`, and `page_layout.go` hold the shared wrappers and geometry.

## Palette

| Role | Token | Value |
| --- | --- | --- |
| Default page/window surface | `torOSPage` | `#FFFFFF` |
| Sidebar, file pane, menu pane | `torOSSidebar` / `torOSMenuPanel` | `#F5F0D0` |
| Main navigation rail body | `torOSNavPanel` | `#FFFFFF` |
| Navigation rail ink | `torOSRailInk` | `#15150F` |
| Navigation rail hover / press | `torOSRailHover` / `torOSRailPressed` | `#ECECE8` / `#DCDCD8` |
| Ticket sidebar seam | `torOSSidebarSeam` | `#BDBDBD` |
| Control / input recessed edge | `torOSControlRecess` / `torOSInputRecess` | `#7F7F7A` / `#5A5A55` |
| Markdown reading surface | `torOSMarkdownSurface` | `#EFECE4` |
| Raised near-white panel band | `torOSPanel` | `#F6F6F2` |
| Inset tab / control well | `torOSInterior` / `torOSControlWell` | `#DDDDDD` |
| Window chrome / separators / framed-pane border | `torOSChrome` / `torOSDivider` | `#DDDDDD` |
| Golden selection / menu hover | `torOSMenuHighlight` | `#EBCB71` |
| Golden menu press | `torOSMenuPressed` | `#D6AE49` |
| Primary ink | `torOSText` / `torOSMenuInk` | `#15150F` |
| Dark accent and focus border | `torOSAccent` | `#454541` |
| Hardware blue (outlines, icons, menus) | `torOSBlue` | `#5668AC` |
| Error / danger outline | `torOSRed` | `#8C3E34` |
| Primary face / outline | `torOSPrimaryFace` / `torOSPrimaryBorder` | `#A0CDF0` / `#5668AC` |
| Danger face / outline | `torOSDangerFace` / `torOSDangerBorder` | `#EDC3BA` / `#8C3E34` |
| Success | `torOSGreen` | `#68A941` |
| Warning | `torOSOchre` | `#905F25` |
| Destination accents | Lavender / Cyan / Purple | `#7C70DA` / `#7ABFC7` / `#8D47B3` |
| Folder icon accent | `torOSIconFolder` | `#C18A1C` |

Blue is a small hardware/icon/menu-outline accent, never a large working
surface. Embedded terminals stay dark and do not follow the light palette.

## Elevation and separation

- **Distinct features** (framed sidebar/file panes, workbench strip, floating
  panes) separate with the shared
  `torOSElevationShadow` (2px right/down, black at 25% alpha) plus their own
  2px light-grey `torOSDivider` border where applicable. Do not rely on loose
  outer margins to separate panes.
- **Within a feature**, use the 2px light-grey separator (`torOSDivider`,
  `SizeSeparator = 2`). Every list routes inter-item rules through the shared
  full-width `appListDivider` / `appJoinListDividers` helpers in `components.go`:
  subtle 2px `torOSRowLine` rules that touch both sides with no horizontal
  padding or inset.
- **Menu panes** use the hard `torOSMenuShadow` (2px right/down, opaque black,
  no blur) as a crisp hardware edge rather than a soft glow. Custom popovers
  and dropdown panes add a 1px blue `torOSMenuBorder` outline.
- **Radii** are capped at 2px for rectangular controls (`Radius`, `RadiusSmall`,
  `RadiusMedium`, `RadiusLarge`, and explicit `gui.RadiusPx(...)`). Exceptions
  are status badges (4px), circular controls (`gui.Circle`), and pill-shaped
  tracks or controls whose radius is half their height. Checkbox wells and
  title-bar bevel controls are square.

## Window title bar in the navigation rail

The top of the far-left rail uses the TorOS window-title treatment as a
seamless strip instead of a framed tile:

- `navigation-title-bar` and `navigation-rail-top` have transparent,
  borderless faces (`torOSTitleBarFill` only) with no blue outer frame or grey
  inner bevel frame. Compact padding (`4px` vertical, `9px` horizontal) absorbs
  the former 2px frame inset.
- A bold 12px title (**PM** collapsed, **Project Manager** expanded), the
  square nested-bevel toggle (`appBevelIconButton`, 28×28 with an 18×18 inner
  white bevel box around its 14px dark icon), and a vertically ribbed grey
  field (`torOSWindowTitleBarRibbing`, 1px `#AAAAAA` ticks) in the expanded
  state.
- Keep the toggle icon, destination icons, and Create icon on the same fixed
  rail icon column in both rail states. Selected destination items compensate
  for their 2px border versus the resting 1px border so content never shifts.

## Navigation rail and sidebars

- Rail: pure-white `torOSNavPanel` body with dark `torOSRailInk` text, 76px
  collapsed with short labels (**Tix**, **QRs**, **Wksp**, **PRs**, **Ports**,
  **Repo**), 196px expanded with icons and full labels. Hover/press use the
  light-grey rail tokens. Active item is a flat golden selection fill with a
  uniformly 2px dark `torOSAccent` outer border and no inset focus outline;
  expanded destination icons use the destination accent (pressed shade when
  selected). The seamless white TorOS title strip stays at the top of the
  rail. Draw a single **3px opaque black shadow** down the full right edge in
  both states, with no blur or second pane shadow. No rail tooltips.
- Stack the pale-yellow Quick Requests and Tickets panels full-width. Show
  `torOSSidebarSeam` only between them. The collapsible heading and the entire
  24px collapsed gutter, including the toggle, use `#F5F0D0`. Center the
  chevron in a target of at least 24×24px; darken the yellow slightly on hover.
- Keep Workspace group labels non-clickable. Mark the current workbench ticket
  independently of the rail destination: full-row `#EBCB71` fill, one 2px
  `#454541` outer edge, no movement of text or icons when selection changes.
- Shared second-sidebar geometry: **no outer page frame**, 280px sidebar,
  8px internal pane padding, **no gap** between sidebar and content, and
  full-bleed pane wrappers so scrollbars sit flush at the pane edge. Distinct
  panes separate by their own 2px border and elevation shadow.
- Change Review and Docs file navigators use the same pale-yellow framed pane
  treatment. Workspaces, Pull Requests, and Tickets share the same geometry
  through `second_sidebar.go`.

## Page layout and density

- Pages sit on the white `torOSPage` background. Page headings use the shared
  `pageHeadingFrame` (8px top/side inset, zero bottom inset) and a flat masthead
  with an inline breadcrumb trail: transparent crumbs with no fill, border,
  radius, or shadow; small colored icons; subtle 1px light-grey slanted
  separators (`torOSDivider`); muted ancestors; and a dark bold selected title
  with the destination-accent icon. Crumbs read as page context, not raised
  tabs or buttons. There is no far-left heading marker.
- Keep the masthead's empty right side empty: do not add ribbing, stripes,
  rails, or other decoration to the right of the breadcrumb trail. The
  masthead stays flat on the white page background with only the inline crumbs.
- Workspace-shell headings span both panes. Keep ancestor crumbs clickable:
  **Tickets** returns to the Workspace browser; the rail opens **Recent
  tickets** across Workspaces. Neither closes the active session.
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
  gaps. Use a subtle 12px status badge: white `torOSPage` face, 1px colored
  border, 4px radius, and 1px vertical / 4px horizontal padding. Keep labels
  readable (at least 4.5:1 contrast) in every row state; never fade the label
  or use a button shadow.

| Ticket status | 1px border | Ink |
| --- | --- | --- |
| Draft | `#858580` | `#454541` |
| In progress | `#6E8FD0` | `#273E72` |
| Blocked | `#B87266` | `#78352D` |
| Done | `#6F9B57` | `#365D26` |

Cancelled reuses the blocked border and ink on the same white face.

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
  Cancel, and default for ordinary tools. Only the rail title toggle uses a
  nested bevel. Recessed controls reverse the lighting: dark top/left only.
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
- **Flat controls:** use dedicated row, tab, menu and rail treatments, never
  ghost action shells. `appListRowButton` keeps lists and trees flat. For
  selected rows and nav items, `appSelectedButton` draws one uniform 2px
  `#454541` outer edge with the selected fill; reserve the edge inside the
  footprint so labels stay put. Exceptions: selected ticket rows in the ticket
  sidebar and Workspace ticket list use `appListRowButtonHighlight` /
  `appSelectedFillButton` for the golden `#EBCB71` highlight fill only, with no
  selected-state border; workbench tabs use the white default-button face with
  a 1px `torOSControlBorder` and 2px outset (see below). `appSelectedFillTheme`
  also disables the outside focus ring so clicking or focusing those controls
  never draws a dark perimeter around the fill. Menu items use fill alone.

### Ticket workbench tabs

- Put the tabs in one shallow neutral `#DDDDDD` strip with a 1px
  `torOSControlBorder` perimeter and no layered recess. Center 28px tabs and
  toolbar controls on the same line. Wrap whole tabs at narrow widths.
- Inactive tabs are flat ghost buttons with regular weight, `torOSControlHover`
  hover, and pressed fill feedback. Raise only the selected tab: shared white
  default-button face, 1px `torOSControlBorder`, hard 2px `#858580` right/bottom
  outset shadow, and bold label—never a dark focus or selection border. Size
  for the bold label in both states. Keep a 20–24px close target inside each
  closeable tab, separate from activation. Closing an inactive terminal must
  not select it. Ticket, Change Review and Docs have no close target.
- Keep **New terminal** on the left, **Restart** (when available) and **Tools**
  on the right. Use tooltips and accessible names to distinguish New terminal
  from global Create and Restart from list Refresh. The dark terminal fills
  the remaining area to the right and bottom edges.

## Inputs and dropdowns

- Route text fields through `appInput`: white (`torOSInputFill`) face, 1px
  blue-grey `torOSInputBorder` outline (`#5668AC`), darker recessed top/left
  border (`torOSInputRecess`), subtle hover/pressed whites, dark `torOSAccent`
  focus border, 2px corners.
- Route selects/comboboxes through `appSelect` / `appCombobox` and the shared
  `appDropdown` popover. Repository and Workspace pickers use the default
  raised trigger and menu states below. Keep any filter above the scrolling
  `appScrollable` options. When the selected label overflows the trigger,
  truncate it with an ellipsis before the chevron (`appTruncateTextEnd`) so
  long labels such as the default model name never spill into adjacent
  controls. Do not call `gui.Select` or `gui.Combobox` directly.

### Active / Archived ticket scope

- Use one 164×28px segmented control (156–176px wide as needed) on a plain
  `#DDDDDD` neutral track with a 1px `torOSControlBorder` perimeter. Inset the
  two equal hit areas 2px total from the outer bounds (80×24px each at 164px).
  No gap, recess, blue face, or separate button frames.
- Only the selected half uses the shared white default button face, 1px
  `torOSControlBorder`, and bold `#15150F` label. The other half stays a ghost
  button with regular dark text and `torOSControlHover` on hover. Selection
  never shifts labels, resizes the track, or adds a dark focus border.
- Expose one named single-choice group, one Tab stop and one selected value.
  Click either half or use Left/Right to select and update the list. Restore
  each scope's own sort when switching back.

## Menus, popovers, and context menus

- All menus use `#F5F0D0`, dark `torOSMenuInk` and a hard 2px black shadow
  right/bottom. Menu items are flat, full-width rows: `#EBCB71` on hover,
  keyboard focus or selection, `#D6AE49` on press.
- Use `appPopover` + `appPopoverMenuTrigger` with a 1px blue pane outline.
  Menu-button chevrons are real SVG chevrons animated by `appChevronIcon`:
  closed, they point toward where the menu will open (down for Tools,
  Workspace Create and dropdowns; up for global Create); while open, they
  rotate over 160ms to point the opposite way. Ticket-row actions use
  `appPopover` with a flat 28×28 hamburger trigger, `appMenuSeparator`
  dividers, and muted static subtitle rows, not a native `MenuButton`. All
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
- Pin global Create to the rail bottom (62×28px collapsed); use a 232px
  popover in both rail states. Preserve the current destination during
  creation. Escape dismisses the topmost menu or dialog and restores focus
  to its invoking control.

## Modals

- Modal frames open with a 180ms 0→1 fade and 0.96→1 scale
  (`appModalViewWithMotion`). Keep the outer go-gui `DialogCfg` transparent,
  borderless, unpadded, and square under the curtain; the animated modal root
  paints the white `torOSPage` fill, 1px `#DDDDDD` border, and 2px corners.
- Use a white `#FFFFFF` body with 12px content insets, `#F6F6F2` title bar
  and footer, and 2px `#DDDDDD` separators, with no dialog drop shadow. Dim
  the window behind the dialog with the dark olive `torOSModalCurtain` scrim
  (`rgba(21,21,15,128)`); the scrim separates the dialog instead of a shadow.
  Use `appModalCloseButton` (24×24px default) and `appModalCancelButton`
  (ghost). Keep header and footer fixed on resize.
- Wizard steps use `wizardStepIndicator`: 36×36 `gui.Circle` numbered steps
  connected by a 1px light-grey rule. The active circle uses the soft
  `torOSPrimaryHover` blue (`#B7DBF6`) face, 1px `torOSPrimaryEdge`
  (`#7999DA`) border, and bold dark number; inactive circles are white with a
  1px `#DDDDDD` border and muted label.
- In **Choose a Workspace** (600px wide where space permits), pin the 28px
  filter above the scrolling results. Use 36–40px flat rows. Highlight the
  entire current result with `#EBCB71` and one 2px `#454541` outer edge.
  Focus the filter on open; Up/Down move the highlight, Enter chooses it.
- In **Create ticket**, keep steps, Workspace and errors above the scrolling
  form and **Create and start work** pinned above the footer.

## Checkboxes, radios, switches, and progress bars

- `appCheckbox`: 14px square `#DDDDDD` well with a darker recessed left/top
  edge, 1px blue `#5668AC` outline, crisp 2px black **X** SVG mark
  (`stroke-width="2"`) when selected, radius 0. Hover/press darken the grey
  well.
- `appRadio`: 14px recessed grey **circle** with only a circular 1px blue
  outline and a circular darker left/top inset edge (no square backing or
  square border around the well). The black selection circle fills ~85% of
  the control minus a 2px radius inset (`torOSRadioInnerRadiusInset`) when
  selected. Checkboxes keep their square well; the radio recess backing is a
  `gui.Circle`.
- `appSwitch`: 34×20px custom row with a recessed `torOSControlRecess` backing
  and an inner pill carrying a 1px blue `torOSControlBlue` outline. The track
  is grey `#DDDDDD` when off and black `#000000` when on; the 13px thumb stays
  white `#FFFFFF` in both states. Animate the track color over 180ms when the
  state changes. Focus never draws a black or outer outline around the switch;
  Space and Enter toggle it, and pointer activation waits for release.
- `appProgressBar`: 8px-high grey `#DDDDDD` track with light-blue `#A0CDF0`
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
  structural chevrons stay muted.

## Scrollbars

Keep the distinctive TorOS scrollbar on every scrollable surface via
`appScrollable`:

- Flush 15px white `#FFFFFF` track (`torOSScrollbarSize` is 15px, 25% thicker
  than the former 12px bar) with a centered 4px `#AAAAAA` groove
  (`torOSScrollGrooveWidth`) that runs **only between** the 20px arrow end
  zones. Do not let the groove extend into or behind the arrows: the end
  zones keep the white track behind their arrows.
- Square `#A0CDF0` thumb, 15px thick and at least 44px long. Use a 1px
  `#7999DA` top/left edge, 2px `#5668AC` right/bottom edge and a hard 2px
  right/bottom `torOSScrollThumbShadow`. Keep the thumb clear of both arrows.
- Leave **6px of plain blue face at each end** along the scroll axis. Between
  those clearances draw 1px `#7999DA` ridges with 2px gaps perpendicular to
  that axis. Rotate the geometry for horizontal bars.
- Center 10px `#AAAAAA` arrows in the white 20px end zones. Thicken both
  shafts and arrowhead strokes by 2px over the original thin glyphs without
  enlarging the end zones. Use the same geometry in dropdown lists.
- Scrollbars overlay the trailing edge with no reserved gutter, so list
  dividers, row highlights, and dropdown rules reach the right edge. Colors
  stay constant across hover/press; idle bars hide when content fits; excluded
  axes are hidden without leaving a blank track. Never add a raw
  `Scrollable: true` container; route through `appScrollable` so page lists,
  dialogs, and dropdowns cannot drift.

## Markdown reading surfaces

Markdown readers such as the ticket reader, work ticket view, Docs content,
and generated batch-ticket detail use the soft warm-grey
`torOSMarkdownSurface` (`#EFECE4`) behind their prose instead of a white page
surface.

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
