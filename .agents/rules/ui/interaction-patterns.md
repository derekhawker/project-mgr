---
paths:
  - "app/src/**/*.jsx"
  - "app/src/**/*.tsx"
  - "app/src/**/*.module.css"
  - "app/packages/ui-lib/**/*.jsx"
  - "app/packages/ui-lib/**/*.module.css"
---

# UI interaction patterns

- Use `ActionMenu` for immediate actions; use `Select`/`FilterableSelect` when the choice is retained as the control's value. Use `FilterableSelect` for long searchable lists.
- Set `ActionMenu`'s `portal` when a popup in a modal or clipping context would otherwise be hidden. Verify the popup, dismissal, and focus in that overlay—not just the trigger.
- Use `Collapsible` for expandable content sections. Use `ActionMenu` only for action popups, not content disclosure.
- Use `Tabs` when it owns simple panel rendering; use `TabList`/`Tab` when the caller owns panel lifetime, such as persistent terminals. Keep auxiliary controls outside tab buttons.
- Use shared `Icon` SVG artwork for icons, never Unicode glyphs. Prefer shared keyboard, focus, dismissal, and accessibility behavior over screen-local implementations.

The UI library reference documents portal, disclosure, select, and tabs APIs: [`app/packages/ui-lib/docs/components.md`](../../../app/packages/ui-lib/docs/components.md).
