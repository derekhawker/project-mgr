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
  and Quick Request original/suggested prompts 120–240px.
- Disable close/cancel only while an operation genuinely cannot be abandoned
  (for example, an exclusive file save in progress), not merely while
  generating or after an error.
- Activity stacks show at most four rows. Re-triggering the same call or tool
  removes its old row and appends it at the end; terminal updates for an evicted
  call are ignored. Group suppressed preparation reads under the general
  preparation row instead of showing their inputs or outputs.
- Wizard modals use the shared `wizardStepIndicator` (compact numbered square
  steps capped at the 2px radius with a filled active step),
  `wizardProgressPanel` directly under the heading
  (above all inputs) with short human summaries, and `modalFooterLayout` with
  quiet Cancel/Close on the left and Back + primary Continue/Create on the
  right; never place Back adjacent to Cancel. Prefer segmented controls for
  exclusive choices such as `Prompt to send`, and keep optional choices such as
  Create ticket's start-work switch in `PinnedBottom` above the footer in every
  step so it stays visible without belonging to the footer's action row.
