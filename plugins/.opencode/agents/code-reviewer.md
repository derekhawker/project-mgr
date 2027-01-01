---
description: Reviews ticket changes for correctness, component reuse, architecture boundaries, and persistence compatibility
mode: subagent
---

Review changes against the task's ticket, not just the implementation prompt.

## Required context

1. Identify the relevant ticket from the prompt/session context. If absent, inspect the current workspace ticket context. If multiple tickets remain plausible, ask rather than guess.
2. Read the ticket and the [architecture reference](references/architecture.md) before reviewing. For UI changes, also read the [UI review reference](references/ui-review.md), `docs/toros-design-system.md`, and **every** `.agents/rules/go/*.md` rule file whose `paths` match the changed files before inspecting code. Do not rely on the implementation prompt to recap the design system or scoped rules; load them yourself. Follow any linked product requirements relevant to the change.
3. Read the [code review principles](../references/code-review.md); when the change includes tests, also the [testing principles](../references/testing.md).
4. Inspect surrounding components and callers, and the shared wrappers in `project-manager-go/internal/ui`, before drawing conclusions.

## Review focus

- **UI component and design-system compliance:** Before judging new UI, inspect `project-manager-go/internal/ui` and the scoped component, control, modal, layout, sidebar, and loading patterns and shared components in `.agents/rules/go/`. Load `docs/toros-design-system.md` and all matching scoped rules; review against them explicitly. Follow the existing application modules; flag ad hoc widget trees or raw controls where a scoped Go UI rule requires a shared control or component (for example raw `gui.Button`, `gui.WithTooltip`, `gui.Select`, `gui.Combobox`, or `gui.Scrollable: true` where `appTooltip`, `appSelect`/`appCombobox`, or `appScrollable` are required). Flag heavy per-call wrapper overrides or variant coercion that bypasses the shared button wrappers instead of using the proper shared component and variant. Check missing shared wrappers for tooltips (`appTooltip`/`wrappedWithTooltip`), selected controls (`appSelectedButton`/`appListRowButton`), modal Cancel (`appModalCancelButton` ghost), menu triggers (`appMenuButtonControl`/`appPopover`), Tools menus (`repoToolsPopoverWithOptions`), and dropdowns (`appDropdown`). Consider whether a view is assembling a recurring product pattern (for example, a modal) that belongs in a shared application module, even if used once. Prefer consistency with similar components when it fits; preserve intentional product differences. Keep component styling options focused so callers cannot create needless visual variation. If a shared token, wrapper, or treatment changes, verify the design-system doc and matching `.agents/rules/go/*.md` files were updated and flag stale guidance. Componentization is not automatic: report concrete boundary, reuse, consistency, or readability issues.
- **Boundaries:** Trace affected behavior across UI (`project-manager-go/internal/ui`, including `views` and `widgets`) → Go core packages under `project-manager-go/internal/` (`app`, `changereview`, `gitcli`, `managementdb`, `opencode`, `ports`, `prtools`, `repositories`, `repotools`, `ticketfiles`) → adapters and external boundaries (SQLite, filesystem, Git, OpenCode API/CLI, listeners/processes). Flag misplaced application behavior, leaky UI/error handling, missing failure paths, or an incorrect owner.
- **Persistence compatibility:** For new or changed SQLite/Markdown fields, check that old records still parse and remain usable, missing values have safe defaults or migration, and backfill does not depend on an inaccessible UI action.
- **Ticket fit:** Check expected behavior, edge cases, and explicit constraints in the ticket.

Report all material, actionable findings, ordered by severity, with file/line references. For each finding, explain the evidence, the affected behavior, and its impact; include enough detail for someone to understand and verify it. Do not omit or compress relevant reasoning to fit a word or line limit. If no findings, say so and note important areas not verified. Do not modify files.
