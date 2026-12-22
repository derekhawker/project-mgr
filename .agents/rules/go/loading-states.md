---
paths:
  - "project-manager-go/internal/ui/**/*.go"
---

# Go loading states

- For initial content loading, use a skeleton in each independently loading
  region. Keep headings, navigation, controls and other static or already loaded
  regions visible. Size each placeholder like its eventual content; use stable,
  bounded regions for unpredictable content so surrounding UI and scroll position
  do not jump as areas resolve.
- Compose loading regions with a shared application-level loading pattern rather
  than ad hoc placeholders. Give each meaningful region one contextual loading
  status; avoid announcing every decorative placeholder or moving focus. Verify
  loading, completion and errors with native assistive technology.
- Prefer static placeholders or respect reduced-motion preferences. The pinned
  go-gui `Skeleton` always shimmers and exposes each shape as a live progress
  bar; do not assume it provides grouped announcements or reduced motion. See
  [research](../../../docs/go-skeleton-loading-research.md) before using it.
- During refresh, retain existing content, controls and scroll position where
  safe, with a localized refreshing status. Disable only unavailable actions;
  identify stale data when it could mislead. Use a skeleton if no content exists.
- For local auto-sync mutations (toggles, inline saves, row actions), never
  replace the loaded region with a loader or insert/remove rows. Keep layout and
  content fixed: apply the change optimistically when safe, disable the affected
  controls or control group while it persists, reserve a stable message/status
  line, and roll back with an inline error if saving fails. Use a control's
  inline `Loading` state (such as `Button.Loading`) when the control keeps its
  width. Reload data quietly after success without clearing the snapshot.
- Replace each skeleton as soon as its region resolves. Show distinct empty and
  error states, with recovery when available; preserve useful prior content on
  refresh failure. For long waits, provide meaningful status or real progress,
  never fabricated percentages. Avoid flashing indicators for short waits and
  never delay ready content merely to prolong a skeleton.
- `Window.QueueCommand` runs a callback on the UI thread but does not by itself
  rebuild layout. Async results applied from a worker must also schedule a
  refresh (`window.InvalidateLayout()` inside the queued callback) or the state
  change stays invisible until an unrelated event forces a frame. Keep request
  generation checks in the same callback.
