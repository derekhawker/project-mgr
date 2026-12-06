---
paths:
  - "app/packages/ui-lib/**"
---

# UI library boundaries

- Keep this package product-neutral: own shared presentation, semantics, and interaction here; keep application state, commands, and product-specific composition in `app/src/`.
- Treat `@ui-lib` as the public API. Keep consumers off internal component paths.
- Put component contract tests in this package's `test/` directory; application tests cover only product-specific composition and wiring.

Use [`README.md`](../../../app/packages/ui-lib/README.md) for package conventions and [`docs/components.md`](../../../app/packages/ui-lib/docs/components.md) for component APIs.
