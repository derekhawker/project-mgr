---
paths:
  - "project-manager-go/internal/ui/**/*.go"
---

# Go application modals

- Compose custom dialogs through the shared `appModalView`/`openAppModal`
  frame in `modal_component.go` instead of duplicating chrome. Set
  `DialogCfg.Padding` to `gui.NoPadding` and `Title` to empty so the frame owns
  compact padding, the title row with close control, optional pinned top and
  bottom regions, the scrollable body, and the fixed footer. `PinnedTop` and
  `PinnedBottom` render outside the body (`<id>-pinned-top`/`<id>-pinned-bottom`)
  so their controls stay visible while the form scrolls; keep the frame's
  header/pinned-top/body/pinned-bottom/footer ordering and do not place pinned
  content inside `Body`.
- The modal root, body, optional pinned top/bottom regions, title bar, and
  fixed footer use the light-grey `torOSPage` / `torOSPanel` `#DDDDDD`
  surface with 12px content insets on the body and 2px `torOSDivider` rules;
  inputs inside modals stay white `torOSInputFill` with dark ink. Keep header
  and footer outside the scrollable body so resizing or long forms do not move
  them.
- Separate dialogs from the window with the dark olive `torOSModalCurtain`
  scrim (`rgba(21,21,15,192)`, 75% opacity), not a drop shadow. `openAppModal` sets
  `DialogCfg.CurtainColor` and the theme keeps `ShadowDialog` nil; do not add
  dialog elevation shadows back. `openAppModal` opens every modal with a 180ms
  0→1 fade and 0.96→1 scale (`appModalViewWithMotion`). Keep the outer
  `DialogCfg` transparent, borderless, unpadded, and square; the animated modal
  root paints the `torOSPage` (`#DDDDDD`) fill, 1px `torOSDivider` (`#B4B4AE`) border,
  and 2px corners under the curtain. Direct `appModalView` callers stay settled.
- Wizard progress uses the shared circular `wizardStepIndicator`: 36×36
  `gui.Circle` steps with a 3px border. The active step has a soft
  `torOSPrimaryHover` (`#B7DBF6`) face with a border matching that fill and a
  dark active number; inactive steps use the `torOSInterior` (`#DDDDDD`) face
  with the active fill (`torOSPrimaryHover`) as their 3px border and muted
  labels, so inactive steps remain visible on the grey modal surface.
- **Choose a Workspace** uses `appModalSizeMedium` (600px where space permits)
  with the 28px filter input pinned above the scrolling results (do not pin a
  `Height` on a `FillFit` input: go-gui adds height to content; use padding for
  compact ~28px height). Results use 36–40px flat rows through the shared flat
  button/row helpers; highlight the entire current result with the neutral
  `torOSSelectionFill` (`#CCCCC6`) and one 2px `#454541` outer edge, not a
  golden menu tint. Focus the filter on open; Up/Down moves the highlight,
  Enter chooses it.
- Pick a shared width-based `appModalSize` instead of raw dimensions: small
  (480, confirm and short rename dialogs), medium (600, focused editors and
  pickers; the default for ticket label editing), large (760, multi-step forms
  such as Workspace creation and deletion), and extra large (880, proposal and
  review workflows such as Create ticket and Create multiple tickets).
  Height defaults to auto: it fits content and caps 24px inside the current
  window viewport so the body scrolls rather than overflowing, and the cap is
  applied to the modal root each frame so resizing the window keeps the dialog
  in view. Use the explicit per-usage `Height` override only when a workflow
  genuinely needs a fixed dialog height (for example the Workspace picker's
  500px list); it pins the height when it fits and clamps to the viewport on
  shorter windows. Do not bake heights into named sizes or reintroduce ad-hoc
  pixel widths.
- Keep header and footer outside the scrollable body. Put workflow progress,
  step indicators, errors, and non-editable context (such as Create ticket's
  Workspace label) in `PinnedTop` above the scrolling form, never in place of
  the footer or title, so the dialog stays readable, keeps its status visible,
  and remains closable after failure.
- Multiline text areas grow with content rather than using a pinned height.
  Use `autoGrowMultilineInput(cfg, minHeight, maxHeight)` so the field fills
  its container width, starts at its compact minimum, expands with wrapped
  lines, and caps so its internal scrollbar takes over without pushing pinned
  regions or surrounding controls out of view. Current ranges: Create ticket
  idea 120–220px, Create ticket body 140–320px, batch idea 140–260px, batch
  body 140–280px, Workspace description 72–160px, New work prompt 140–280px,
  and Quick Request original/suggested prompts 120–240px. Multiline inputs
  use the scoped white-track stock scrollbar (`appInputScrollTheme` /
  `appSidebarInputScrollTheme`) so their track and gutters stay white and the
  thumb uses `torOSScrollThumb`, never a grey page gutter inside the field.
- Use `appModalCancelButton` for every modal footer cancel (quiet ghost style,
  not the default white action face) and `appModalCloseButton` for the header
  close (compact default bordered icon button). Keep Cancel on the left,
  visually quieter than the confirming action. Confirming delete/discard
  actions use `appDangerButton` (muted brick-red face); primary
  Continue/Create actions use the light-blue scrollbar-button primary face.
  Destructive icon buttons use the danger variant.
- Disable close/cancel only while an operation genuinely cannot be abandoned
  (for example, an exclusive file save in progress), not merely while
  generating or after an error.
- Activity stacks show at most four rows. Re-triggering the same call or tool
  removes its old row and appends it at the end; terminal updates for an evicted
  call are ignored. Group suppressed preparation reads under the general
  preparation row instead of showing their inputs or outputs.
- Wizard modals use the shared `wizardStepIndicator` (compact 36×36 circular
  numbered steps with 3px borders; the active circle and its border share the
  soft-blue fill, and inactive circles keep the active fill as their border),
  `wizardProgressPanel` directly under the heading
  (above all inputs) with short human summaries, and `modalFooterLayout` with
  quiet Cancel/Close on the left and Back + primary Continue/Create on the
  right; never place Back adjacent to Cancel. Prefer segmented controls for
  exclusive choices such as `Prompt to send`, and keep optional choices such as
  Create ticket's start-work switch in `PinnedBottom` above the footer in every
  step so it stays visible without belonging to the footer's action row.
