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

- Compose dialogs through the shared `appModalView`/`openAppModal` frame in
  `internal/ui/widgets/modal_component.go`. The frame owns the compact padding,
  title row with close control, progress strip, pinned regions, scrollable
  body, and fixed footer; set `DialogCfg.Padding` to `gui.NoPadding` and
  `Title` empty. Keep header/footer outside the scrollable body, and keep
  `ProgressStrip`, `PinnedTop`, and `PinnedBottom` outside `Body` so progress,
  errors, step indicators, and persistent choices stay visible while the form
  scrolls. Do not place pinned/progress content inside `Body`.
- Open every workflow modal with an editable input through `openInputModal`, not
  `openAppModal` directly: it centralizes the no-outside-dismiss policy so
  clicking the curtain never discards typed input, while Escape/Cancel/explicit
  close remain. Use `openAppModal` for confirmations and non-input dialogs. Use
  the shared modal scale (`appModalSizeSmall`/`Medium`/`Large`/`ExtraLarge`)
  rather than raw widths; height defaults to auto, capped inside the viewport
  each frame so resizing keeps the dialog visible. Pass an explicit `Height`
  only when a workflow genuinely needs a fixed height, never baked into a named
  size. `openAppModal` applies the shared open motion; direct `appModalView`
  callers stay settled. Dialogs separate from the window with the shared
  modal curtain, not dialog elevation shadows.
- Use `appModalCancelButton` for modal footer cancel and `appModalCloseButton`
  for the header close; keep Cancel quieter than the confirming action.
  Confirming delete/discard actions use `appDangerButton`; destructive icon
  buttons use the danger variant. Disable close/cancel only while an operation
  genuinely cannot be abandoned (for example an exclusive file save in
  progress), not merely while generating or after an error.
- Wizard progress uses `wizardStepBreadcrumb` and `wizardProgressPanel` inside
  `ProgressStrip` directly under the header (above all inputs): previous steps
  are clickable back targets receiving the 1-based step number, completed steps
  show a checkmark, future steps are plain muted text, and the active step is
  emphasized. Navigating back clears step-scoped errors and restores that step's
  primary focus target. When a workflow guard blocks going back (saving,
  loading, recovery, saved tickets), pass a nil callback so the completed step
  is static text with no button role, hover fill, or pointing-hand cursor.
  Keep modal footer order quiet Cancel/Close on the left and Back + primary
  Continue/Create on the right; never put Back adjacent to Cancel. Keep
  optional choices such as Create ticket's start-work switch in `PinnedBottom`
  above the footer on every step, not inside the footer action row.
- Editable workflow modal fields submit on unmodified Enter through
  `modalEnterSubmit(cfg, submit)` (`internal/ui/modal_submit.go`). Build
  multiline fields with `autoGrowMultilineInput(cfg, minHeight, maxHeight)`
  first, then pass through `modalEnterSubmit` so `SubmitOnEnter` is set: Enter
  runs the same submit action as the primary footer button, Shift+Enter inserts
  a newline. Keep validation and busy guards inside the submit action itself.
  Multiline fields grow with wrapped content up to their cap and then scroll
  internally; never pin an explicit `Height` on a `FillFit` multiline input
  (go-gui adds `Height` to content height) or freeze it with `FillFixed`.
- **Choose a Workspace** uses the shared medium modal size with its filter input
  pinned above scrolling results and the flat row helper; focus the filter on
  open, Up/Down moves the highlight, Enter chooses it, and highlight the whole
  current result. Do not pin a height on a `FillFit` filter input.
- Activity stacks show at most four rows; re-triggering the same call or tool
  removes its old row and appends it at the end, and terminal updates for an
  evicted call are ignored. Group suppressed preparation reads under the general
  preparation row instead of showing their inputs/outputs.
- Modal footer action buttons (Generate Proposal, Create, Save, Apply) do not
  show a checkmark icon; keep non-check icons such as folder, plus, chevron,
  refresh, or trash where they communicate a different action. Visual tokens
  and surfaces live in the design system and shared modal helpers, not rules.
