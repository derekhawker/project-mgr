---
paths:
  - "**/*_test.go"
  - "**/*.test.*"
  - "**/*.spec.*"
  - "**/test/**"
  - "**/tests/**"
---

# Test behavior, not fixtures

- Test meaningful behavior and observable outcomes: choose assertions that would fail if the behavior broke.
- Use mocks and fixtures to control dependencies or inputs, not as the thing being proved. Asserting only that a mock returns what the test configured proves nothing about the application.
- Do not write tests that merely restate static configuration, source text, or prompt wording. If the goal is to change an agent's behavior, evaluate that behavior in a real session; a string assertion cannot establish it.
- **Never test visuals outside an isolated unit test for the discrete visual
  component that owns the treatment.** Visual styling is configuration: colors,
  fills, borders, shadows, icon tint, font styles, padding/spacing, control
  sizes, and visual label/icon positioning belong only in focused component
  render tests (for example a shared button or widget's own test). Do not
  assert or duplicate visual configuration through feature, screen, workflow,
  integration, or aggregate layout tests. Test those at the behavior and
  structure level; verify appearance through native visual review.
- **Classify UI tests before editing them.** Keep and update tests that assert
  user-visible behavior, state transitions, accessibility roles/labels,
  visibility, persistence, or required layout/geometry (fit, alignment,
  overflow, clipping). Do not assert theme tokens, exact
  colors/fills/borders/shadows/fonts/radii, or copied style config in feature,
  screen, navigation, or aggregate layout tests.
- **When a visual/theme configuration change makes a token or style assertion
  fail, delete the assertion, or delete the whole test if that was its only
  purpose. Do not update the expected color/token to match the new
  configuration.** Only the discrete visual component that owns a treatment
  may test that treatment; when its design changes, update or remove that
  component test deliberately rather than churning expectations. Verify the
  new appearance by native visual review. Geometry required to prevent
  clipping/overflow is behavior; a pixel value that merely restates a theme
  token is configuration.
