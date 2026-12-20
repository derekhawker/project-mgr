# Go skeleton loading: UX and accessibility research

## Recommendation

Treat each independently loaded area as its own state, not the whole page as
one load. Keep static headings, navigation, controls, and already available
areas visible. Reserve the affected area's geometry and replace its content
in place, without shifting surrounding content or the user's scroll position.
These are requirements for this project; design-system guidance below is not
itself a WCAG requirement.

- **Initial load:** Use placeholders shaped and sized like the expected content;
  remove them as soon as that area resolves. Match container, row, spacing and
  responsive dimensions, not just the gray shapes. Exact height is not always
  predictable for variable-length results: reserve a stable viewport or bounded
  region rather than promise that arbitrary content can never resize. Atlassian
  recommends matching size and shape to avoid jumps; Carbon recommends skeletons
  for structured containers and data, not generally for action controls or
  whole modals ([Atlassian skeleton](https://atlassian.design/components/skeleton/usage),
  [Carbon loading](https://www.carbondesignsystem.com/building-blocks/core/patterns/loading)).
- **Refresh:** Prefer retaining last-known content, its position and usable
  controls, with a localized refreshing status; identify stale content if it
  could mislead. Disable only actions that actually cannot run. Carbon suggests
  inline loading for small refreshes; Material places refresh indication over
  or adjacent to content ([Carbon inline loading](https://carbondesignsystem.com/components/inline-loading/usage),
  [Material loading indicator](https://m3.material.io/components/loading-indicator/guidelines)).
  If there is no prior content, show that area's skeleton instead.
- **Fast and slow requests:** Avoid a distracting flash for very short waits;
  a delayed visual indicator is a product choice, not a standard threshold.
  Material recommends no indicator under 200 ms, while Atlassian's *spinner*
  guidance says only show one for expected waits over one second; neither
  defines a mandatory skeleton delay ([Material](https://m3.material.io/components/progress-indicators/guidelines),
  [Atlassian spinner](https://atlassian.design/components/spinner/usage)).
  Don't delay showing ready content merely to fill a minimum animation time.
  For a prolonged wait, show meaningful status or real progress if known, not
  a fabricated percentage; allow other areas to remain usable.
- **Resolved, empty, failed:** Resolve each area independently, including a
  genuine empty state distinct from a failure. Explain a failure and offer a
  retry or other appropriate recovery when available; keep useful prior data
  visible on refresh failure and say it may be stale. Do not leave a perpetual
  skeleton on error. Carbon recommends contextual empty/error explanations and
  actionable next steps ([empty states](https://www.carbondesignsystem.com/building-blocks/core/patterns/empty-states)).

## Accessibility and motion

- **Web standard scope:** WCAG 2.2 [4.1.3](https://www.w3.org/WAI/WCAG22/Understanding/status-messages)
  (AA) applies to status messages in markup-language content: their role or
  properties must be programmatically determinable so assistive technology can
  present them without focus. It does not mandate a skeleton or an announcement
  for every individual placeholder. Native Go is not HTML; use the principles
  and platform accessibility APIs, and verify the actual native experience.
- Give each meaningful loading region a concise, contextual status such as
  “Loading tickets”; convey completion, empty and failure when relevant without
  stealing focus or announcing every placeholder line. Carbon explicitly advises
  conveying completion when a loading indicator disappears
  ([Carbon accessibility](https://www.carbondesignsystem.com/building-blocks/core/components/loading/accessibility)).
  On the web, a pre-existing `role="status"` region is one sufficient technique,
  not a mandatory implementation; it is normally polite and atomic
  ([W3C ARIA22](https://www.w3.org/WAI/WCAG22/Techniques/aria/ARIA22)).
  `aria-busy` can describe a region being updated, but is not by itself proof
  that start and completion were announced ([WAI-ARIA](https://www.w3.org/TR/wai-aria/#aria-busy)).
  Coalesce simultaneous updates where possible without hiding meaningful errors.
- Prefer static placeholders, especially for reduced motion. WCAG [2.2.2](https://www.w3.org/WAI/WCAG22/Understanding/pause-stop-hide)
  (A) requires a pause, stop or hide mechanism for automatically starting,
  nonessential motion lasting over five seconds alongside other content; its
  preload exception is conditional, not a blanket exemption for an independent
  region. [2.3.3](https://www.w3.org/WAI/WCAG22/Understanding/animation-from-interactions)
  (AAA) covers disabling nonessential motion triggered by interaction. The W3C
  `prefers-reduced-motion` technique is a web technique, not a native Go API
  ([C39](https://www.w3.org/WAI/WCAG22/Techniques/css/C39)). Atlassian also
  recommends avoiding shimmer in very short or dense loading states
  ([skeleton usage](https://atlassian.design/components/skeleton/usage)).

## Pinned go-gui support and limits

The project pins `github.com/go-gui-org/go-gui` `v0.101.1-0.20261219230049-6f7a82773502`
([go.mod](../project-manager-go/go.mod)). At that revision:

- [`gui.Skeleton` and `SkeletonCfg`](https://github.com/go-gui-org/go-gui/blob/6f7a82773502/gui/view_skeleton.go)
  support rectangular and circular shapes, sizing and bounds, radius, theme or
  custom colors, IDs, and accessibility label/description. The
  [showcase](https://github.com/go-gui-org/go-gui/blob/6f7a82773502/examples/showcase/demo_feedback.go#L378-L448)
  and [guide](https://github.com/go-gui-org/go-gui/blob/6f7a82773502/examples/showcase/docs/widget_skeleton.md)
  compose text lines and avatar/card shapes. An empty skeleton needs explicit
  dimensions or fill sizing; `Invisible` removes its space.
- Each widget exposes a busy, live progress-bar role with a localized default
  “Loading” label. Multiple bars may therefore produce redundant accessibility
  nodes; the showcase's visual composition is not evidence of a good grouped
  announcement experience. Its live-region synchronization announces changed
  values of existing live nodes, not newly added or removed nodes
  ([source](https://github.com/go-gui-org/go-gui/blob/6f7a82773502/gui/a11y_tree.go#L144-L163)).
  A disappearing skeleton alone cannot be assumed to announce completion.
- The widget always registers a repeating 1.5-second shimmer; `Disabled` does
  not stop it and the implementation has no reduced-motion check or static
  option. A static custom placeholder and a separate region-level status may be
  preferable; setting identical colors would hide the band but still runs the
  animation. Verify native accessibility exposure, announcement behavior and
  reduced-motion settings on target platforms with assistive technology; the
  source alone does not establish end-to-end accessibility.
