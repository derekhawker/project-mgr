---
paths:
  - "app/src/**/*.test.*"
  - "app/src/**/*.spec.*"
  - "app/test/**"
  - "app/packages/ui-lib/test/**"
---

# UI test ownership

- Test a UI-library component's props, semantics, accessibility, and interaction in `app/packages/ui-lib/test/`; test its use in a product screen only for app-specific composition or wiring.
- Keep app DOM tests focused on product behavior. Do not duplicate the component library's prop and interaction tests there.

See [`app/packages/ui-lib/docs/components.md`](../../../app/packages/ui-lib/docs/components.md) for component APIs and test locations.
