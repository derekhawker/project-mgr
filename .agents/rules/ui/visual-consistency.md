---
paths:
  - "app/src/**/*.tsx"
  - "app/src/**/*.module.css"
  - "app/packages/ui-lib/**"
---

# Visual consistency

- In a control group, align labels and control heights, use consistent typography, and size controls for their content before wrapping.
- Reuse established list patterns for row spacing, primary text, metadata, and selection; use navigation spacing tokens between stacked controls.
- Opening or closing a popup must not move surrounding content. Verify the popup open, including near edges and in scrolling containers.
- Inspect and correct the affected screen in its relevant states and window sizes, following [GUI testing](../../../docs/gui-testing.md#wayland-visual-checks); a screenshot alone is not acceptance.
