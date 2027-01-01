# UI review reference

Use this guidance when reviewing changes that affect application screens or shared UI components.

## Required reading before reviewing Go UI

Load these sources yourself before inspecting the diff; do not rely on the implementation prompt to summarize them:

1. `docs/toros-design-system.md` — shared TorOS palette, geometry, wrappers, controls, menus, scrollbars, and tooltips.
2. Every `.agents/rules/go/*.md` file whose YAML `paths` match the changed Go UI files (at minimum `controls.md`, `page-layout.md`, `sidebar.md`, and `modals.md` when those areas change).
3. `project-manager-go/internal/ui/widgets/theme.go`, `components.go`, `buttons.go`, the shared wrappers touched by the change, and pure ticket presentation helpers under `project-manager-go/internal/ui/views/` when relevant.

## Wrapper and design-system checklist

Flag any of these as material findings, with file/line evidence:

- Raw go-gui controls where a shared wrapper exists: `gui.Button`/hand-styled button trees instead of `appButton`/`appActionButton`/`appPrimaryButton`/`appDangerButton`/`appGhostButton`/`appIconButton`/`appLabeledIconButton`; raw `gui.WithTooltip` instead of `appTooltip`/`wrappedWithTooltip`; raw `gui.Select`/`gui.Combobox` instead of `appSelect`/`appCombobox`; raw `Scrollable: true` instead of `appScrollable`; raw `MenuButton`/`Popover`/`ContextMenu` instead of `appMenuButtonControl`/`appPopover`/`appContextMenu`; hand-built Tools-menu rows instead of `repoToolsPopoverWithOptions`.
- Heavy per-call wrapper overrides or variant coercion that bypasses the shared button/component contract instead of choosing the proper shared variant. Buttons should stay simple shared components, not layered frames that suppress or force variants.
- Missing shared wrappers or treatments: tooltips missing `appTooltip` (must use yellow `torOSMenuPanel` card), selected buttons/tabs/rows missing `appSelectedButton`/`appListRowButton`'s uniform 2px dark outer border and inset-focus suppression, modal Cancel not using `appModalCancelButton` ghost style, dropdown triggers not matching default buttons/open yellow, menu buttons not open-yellow, Tools-menu headers not yellow or clickable rows missing colored play icons, scrollbars not using the full-length groove/20px `->` arrow tokens, breadcrumbs still styled as raised tabs, or rail title tile retaining a border.
- Stale design-system docs or scoped rules when a token or shared treatment changes; flag missing updates to `docs/toros-design-system.md` and matching `.agents/rules/go/*.md`.

## Presentation and product fit

- Review the change in its real screen and interaction context. Consider hierarchy, composition, typography, color, spacing, density, alignment, and visual rhythm; assess whether the result feels intentional and coherent, not only whether it preserves the prior layout.
- Check whether standardizing a pattern clarifies the experience or erases a useful distinction. Prefer coherence over uniformity and preserve purposeful variation.
- Inspect nearby views, application modules, and shared controls in `project-manager-go/internal/ui/` and the scoped component, modal, layout, sidebar, and loading rules in `.agents/rules/go/` before flagging or recommending a new component. Keep product-neutral presentation primitives reusable and product-specific composition and behavior in application modules. Treat missing shared wrappers, raw controls, wrapper variant overrides, and stale design-system rules as actionable component-reuse findings, not style preferences.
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
