---
paths:
  - "app/src/**/*.jsx"
  - "app/src/**/*.tsx"
  - "app/src/**/*.module.css"
---

# UI component boundaries

- Before adding a control or behavior, check `@ui-lib`, then `app/src/components/` and nearby views for an existing fit.
- Use the shared primitive that owns the control's semantics and interaction. In particular, use `Button`/`IconButton` instead of recreating shared buttons, and use the matching menu, form, tab, or disclosure component.
- Keep views focused on composing components and wiring screen behavior. Use shared presentation components such as `Heading` and `Button`, and app components for coherent product-specific controls; reserve raw HTML for structure and semantics no component owns.
- Centralize repeated behavior in app components. Extract a coherent element when separating its presentation or interaction makes it easier to understand or change, even for one use.
- Keep shared UI-library components product-neutral. App components compose them with app meaning; do not put application state, commands, or Tauri behavior in the library.
- Keep styling APIs focused on intended product use; avoid per-screen copies and caller overrides that create inconsistent controls.

See [`app/packages/ui-lib/README.md`](../../../app/packages/ui-lib/README.md) and [`app/packages/ui-lib/docs/components.md`](../../../app/packages/ui-lib/docs/components.md) for public imports and supported components.
