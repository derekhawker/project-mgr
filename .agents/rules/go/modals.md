---
paths:
  - "project-manager-go/internal/ui/**/*.go"
---

# Go application modals

- Compose custom dialogs through the shared `appModalView`/`openAppModal`
  frame in `modal_component.go` instead of duplicating chrome. Set
  `DialogCfg.Padding` to `gui.NoPadding` and `Title` to empty so the frame owns
  compact padding, the title row with close control, the scrollable body, and
  the fixed footer.
- Pick a shared `appModalSize` instead of raw dimensions: small (480, confirm
  and short rename dialogs), medium (600, focused editors and pickers; the
  default for ticket label editing), large (760×600, multi-step forms such as
  Workspace creation and deletion), and extra large (880×680, proposal and
  review workflows such as Create ticket and Create multiple tickets). Use the
  explicit `Height` override only when a size needs a different fixed height;
  do not reintroduce ad-hoc pixel widths.
- Keep header and footer outside the scrollable body. Workflow errors and
  progress belong in the body's reserved status slot, never in place of the
  footer or title, so the dialog stays readable and closable after failure.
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
  Create ticket's start-work switch in the body rather than the footer.
