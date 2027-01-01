---
paths:
  - "project-manager-go/internal/ui/widgets/modal_component.go"
  - "project-manager-go/internal/ui/widgets/modal_wizard.go"
  - "project-manager-go/internal/ui/widgets/components.go"
  - "project-manager-go/internal/ui/modal_escape.go"
  - "project-manager-go/internal/ui/modal_submit.go"
  - "project-manager-go/internal/ui/batch_tickets.go"
  - "project-manager-go/internal/ui/change_review_ui.go"
  - "project-manager-go/internal/ui/create_ticket.go"
  - "project-manager-go/internal/ui/newwork.go"
  - "project-manager-go/internal/ui/quick_requests.go"
  - "project-manager-go/internal/ui/ticket_management.go"
---

# Go application modals

- Compose custom dialogs through the shared `appModalView`/`openAppModal`
  frame in `internal/ui/widgets/modal_component.go` instead of duplicating chrome. Set
  `DialogCfg.Padding` to `gui.NoPadding` and `Title` to empty so the frame owns
  compact padding, the title row with close control, an optional progress strip
  directly below the header, optional pinned top and bottom regions, the
  scrollable body, and the fixed footer. `ProgressStrip`, `PinnedTop`, and
  `PinnedBottom` render outside the body so progress, status, errors, and
  persistent choices stay visible while the form scrolls; keep the frame's
  header/progress-strip/pinned-top/body/pinned-bottom/footer ordering and do
  not place pinned or progress content inside `Body`.
- Open every workflow modal containing an editable input through
  `openInputModal` rather than `openAppModal` directly. The wrapper delegates
  to `openAppModal` and centralizes the no-outside-dismiss policy, so clicking
  the curtain or outside the dialog never closes an input workflow by accident;
  keep Escape, Cancel, and explicit close controls. Use `openAppModal` for
  confirmations and non-input dialogs.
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
- Wizard progress uses the shared `wizardStepBreadcrumb` row instead of a
  circular stepper: previous steps are clickable and navigate back to their
  step, completed steps show `checkmark-o` before the label, future steps use
  plain unbolded muted text, and the active step uses a light-blue badge with a
  dark label. Previous-step callbacks receive the 1-based step number; clear
  step-scoped errors when navigating back and restore the step's primary focus
  target. While a workflow guard blocks going back (saving, loading, recovery,
  or saved tickets), pass a nil callback so the completed step stays static
  text with no button role, hover fill, or pointing-hand cursor. Use the shared
  slanted `pageBreadcrumbSeparator()` between steps.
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
- Keep header and footer outside the scrollable body. Put workflow progress in
  `ProgressStrip` directly below the header, and put step indicators, errors,
  and non-editable context (such as Create ticket's Workspace label) in
  `PinnedTop` above the scrolling form, never in place of the footer or title,
  so the dialog stays readable, keeps its status visible, and remains
  closable after failure.
- The progress strip is one full-width rectangle immediately below the modal
  header (replacing the header separator), with background
  `torOSProgressStripFill` (`#454541`), text `torOSProgressStripInk` (`#aaa`),
  and 1px black (`torOSProgressStripBorder` `#000000`) top and bottom rules.
  Render all displayed workflow progress information inside it
  (`wizardProgressPanel` in `ProgressStrip`), including its title, status rows,
  and status text; status dots may keep their status colors, but every text
  label in the strip uses the strip ink.
- Every editable workflow modal text field submits on unmodified Enter through
  `modalEnterSubmit(cfg, submit)` (`internal/ui/modal_submit.go`). For
  multiline fields, build `autoGrowMultilineInput` first and pass it through
  `modalEnterSubmit` so `SubmitOnEnter` is set: Enter runs the same submit
  action as the primary footer button, while Shift+Enter inserts a newline
  instead of submitting. Single-line modal fields also use `modalEnterSubmit`;
  leave validation and busy guards inside the submit action.
- Multiline text areas grow with content rather than using a pinned height.
  Use `autoGrowMultilineInput(cfg, minHeight, maxHeight)` so the field fills
  its container width, starts at its compact minimum, expands with wrapped
  lines, and caps so its internal scrollbar takes over without pushing pinned
  regions or surrounding controls out of view. Current ranges: Create ticket
  idea 120–220px, Create ticket body 140–320px, batch idea 140–260px, batch
  body 140–280px, Workspace description 72–160px, New work prompt 140–280px,
  and Quick Request original/suggested prompts 120–240px. Multiline inputs
  use the transparent stock scroll track plus the non-interactive `gui.DrawCanvas`
  TorOS scrollbar overlay; the local go-gui fork fits textarea bar geometry
  inside the input border with full-height or full-width single-axis bars, and
  `appInput` reserves trailing right/bottom `torOSScrollbarSize` padding so the
  bar never covers text.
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
- Wizard modals use the shared `wizardStepBreadcrumb` navigation row
  (previous steps clickable/back, completed `checkmark-o`, active badge, plain
  unbolded future labels), `wizardProgressPanel` inside the modal
  `ProgressStrip` directly under the heading (above all inputs) with short
  human summaries, and `modalFooterLayout` with quiet Cancel/Close on the left
  and Back + primary Continue/Create on the right; never place Back adjacent
  to Cancel. Prefer segmented controls for exclusive choices such as
  `Prompt to send`, and keep optional choices such as Create ticket's
  start-work switch in `PinnedBottom` above the footer in every step so it
  stays visible without belonging to the footer's action row.
- Modal footer action buttons (including Generate Proposal, Create, Save, and
  Apply actions) do not show a checkmark icon; keep non-check icons such as
  folder, plus, chevron, refresh, or trash where they communicate a different
  action.
