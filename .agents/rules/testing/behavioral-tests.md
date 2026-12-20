---
paths:
  - "**/*.rs"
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
