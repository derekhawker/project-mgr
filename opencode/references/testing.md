# Testing principles

Applies to any codebase: frontend, backend, libraries, tools. Project instructions
override where they differ. Tests exist to catch real defects in behavior we own.

## What a good test is

Tests verify behavior through public interfaces, not implementation details. Code
can change entirely; tests shouldn't. A good test reads like a specification, so
"user can checkout with valid cart" tells you exactly what capability exists, and
it survives refactors because it doesn't care about internal structure. One
logical assertion per test, named for what happens, not how.

## Seams: where tests go

A seam is the public boundary you test at: the interface where you observe
behavior without reaching inside. Tests live at seams, never against internals.

Agree the seams before writing any test. Write down the seams under test and have
the user confirm them, normally as part of the ticket's approval and acceptance
checks, not as a separate round; if they are obvious, state them in the plan and
proceed. A delegate writes tests only at seams named in its assignment. You can't
test everything. Agreeing the seams up front is how effort lands on the critical
paths and complex logic instead of every edge case. If unclear, ask: what is the
public interface, and which seams should we test?

## Choose the level

- Find the layers and boundaries. A boundary is where our code meets something we
  don't own or can't run in-process: network or API calls, database, filesystem,
  clock, OS, other services.
- Integration tests run all of our own code and fake only the boundary. For a UI
  app that usually means real components, hooks, and services with the API layer
  mocked. Prefer them for anything that is mostly orchestration or glue.
- Applications that wire libraries and parts together get their value from the
  wiring. Unit tests of each part in isolation miss the integration points, which
  is where the logic and the bugs are.
- Unit tests fit isolated logic with real inputs and outputs, and product-neutral
  low-level libraries.
- Heavy mocking of our own modules means the test is at the wrong level. Move it
  up and run the real code. Example: test an "Item Create" dialog by rendering it
  with its real parts and asserting that valid input creates the item through the
  mocked API, not by mocking its collaborators.
- Integration tests are not end-to-end tests. They stay in-process and fake only
  the boundary. Whether to add true end-to-end tests is project policy.

## Anti-patterns

- **Implementation-coupled.** Mocks our own collaborators, tests private methods,
  asserts call counts or order, or verifies through a side channel, such as
  querying the database instead of using the interface. The tell: the test breaks
  when you refactor but behavior hasn't changed. At a boundary, asserting the
  content of an outgoing request is legitimate when that request is the behavior;
  asserting that a call happened, or how many times, is not.
- **Tautological.** The assertion recomputes the expected value the way the code
  does (`expect(add(a, b)).toBe(a + b)`, a snapshot derived the same way, a
  constant asserted equal to itself), so it passes by construction and can never
  disagree with the code. Expected values must come from an independent source: a
  known literal, a worked example, the spec.
- **Circular mocks.** Setting a mock value and then asserting that value, or only
  asserting a mock was called. The result must come from behavior that the mock's
  data flows through. Never test the mock.
- **Testing the boundary.** Don't test the API layer against mocked data.
- **Testing configuration.** Don't assert that a config file has a field, that an
  options object has a key, or that a route table lists a route. Configuration
  exists to avoid tests. Much code is configuration: styling, theming, constants,
  wiring tables. A button being red is not a requirement. Exception: a low-level
  library whose props must be shown to take effect.
- **Testing external libraries.** Know what each library owns, and don't re-test
  its documented behavior. Test how our code uses it.
- **Horizontal slicing.** Writing all tests first, then all implementation. Bulk
  tests verify imagined behavior: they test the shape of things, go insensitive to
  real changes, and commit to a test structure before you understand the
  implementation. Work in vertical slices: one test, one implementation, repeat,
  letting each slice teach the next.

## Find the bugs before writing tests

1. **Before implementing,** list the areas likely to hide subtle bugs. For each,
   state the likely mistakes and the plausible alternative interpretations of the
   requirement. Then devise a check where those interpretations give different
   results. Prefer asymmetric and boundary examples on both sides of each boundary.
2. **After implementing,** for high-risk areas, re-derive the expected result
   independently in a fresh context, without reading the production code and
   without reusing its helper functions. Compare it with the real output and
   investigate every difference.
3. When unsure about a detail, settle it with independent reasoning in a fresh
   context, not by reading what the code currently does.
4. Where feasible, use property-based or randomized tests to explore the input
   space. Spend little effort on "does not crash" properties. Bias generation
   toward interesting states and code paths: use structured inputs that reach
   distinct branches, instead of random data that all falls into the same error
   path.
