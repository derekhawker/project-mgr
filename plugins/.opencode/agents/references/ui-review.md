# UI review reference

Use this guidance when reviewing changes that affect application screens or shared UI components.

## Presentation and product fit

- Review the change in its real screen and interaction context. Consider hierarchy, composition, typography, color, spacing, density, alignment, and visual rhythm; assess whether the result feels intentional and coherent, not only whether it preserves the prior layout.
- Check whether standardizing a pattern clarifies the experience or erases a useful distinction. Prefer coherence over uniformity and preserve purposeful variation.
- Inspect nearby views, application modules, and shared controls in `project-manager-go/internal/ui/` and the scoped component, modal, layout, sidebar, and loading rules in `.agents/rules/go/` before flagging or recommending a new component. Keep product-neutral presentation primitives reusable and product-specific composition and behavior in application modules.
- Raise component-boundary concerns only when reuse, consistency, behavior, or readability are materially affected.

## Interaction and accessibility

- Check keyboard operation, focus visibility, semantic structure, accessible names and states, and contrast.
- Consider responsive layouts and content extremes, including long labels, empty results, loading, and errors, when relevant to the change.
- Evaluate the complete interaction and feedback path, not just a static screenshot.

## Validation and ownership

- Automated Go UI tests cover semantics, interaction, and deterministic headless `TestRender` layout-tree or chrome geometry assertions where the suite relies on them. Inspect widget-tree and state behavior through stable IDs and named actions; use headless `TestRender` layout trees or the F12 inspector before reaching for screenshots, and reserve screenshots at relevant sizes and native Wayland for actual visual appearance, fonts, wrapping, or platform-specific checks.
- Follow `docs/ux/index.md` and the affected screen specification for UX requirements. Before reviewing product-behavior changes, consult `docs/application-workflows.md`.
- Respect the application boundary: Go owns application behavior, validation, state changes, persistence, and process ownership; the go-gui UI presents display state and dispatches named user actions through the owning workflows and adapters.

For each issue, cite the relevant code and explain the user impact and why the behavior conflicts with the applicable requirement or pattern. Keep observations distinct from actionable findings.
