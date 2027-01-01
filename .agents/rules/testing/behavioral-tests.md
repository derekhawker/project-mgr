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
