# Tauri Testing Cliff Notes

Practical Linux testing notes for this repository, based on current Tauri v2
and Rust guidance.

## Unit and integration tests

- **Put application behavior in Rust.** Test validation, state transitions,
  persistence, process decisions, and command result/error serialization without
  launching a desktop. Keep these behaviors in Rust services/functions that can
  be called without constructing a Tauri `AppHandle` or invoking a command.
  `cargo test` runs Rust's unit and integration tests; Rust tests can use `#[test]`
  and `#[cfg(test)]`. See *The Rust Programming Language*, Chapter 11, “Writing
  Automated Tests.”
- **Treat a Tauri command handler as an adapter.** It should deserialize the
  request, resolve Tauri-owned state (such as the selected Workspace or app
  setting), delegate to ordinary Rust behavior, and serialize the result/error.
  Put policy and workflows below that boundary. If important behavior can only
  be tested by calling a handler, extract it behind a non-Tauri Rust interface
  with explicit inputs and dependencies rather than building a test around the
  handler.
- **Validate each boundary at its owner.** Rust tests call the production Rust
  functions/services and check behavior. Frontend tests check the command name,
  payload, and how the view handles returned values and errors. Command-manifest
  tests check that the frontend, DTO contract, and registered command inventory
  agree. These checks establish adapter contracts and Rust behavior; they do not
  claim that Tauri IPC itself ran. This matches the repository's [GUI testing
  boundaries](gui-testing.md) and [integration-test matrix](integration-test-matrix.md).
- **Mock IPC only to test the frontend contract.** Tauri's
  `@tauri-apps/api/mocks` `mockIPC` intercepts frontend IPC; `mockWindows`
  provides window labels, not real window properties. Clear mock state between
  tests. These mocks do not execute Rust and therefore do not replace Rust
  service tests or real integration coverage. See Tauri v2’s “Mocking” testing
  guide.
- **Separate deterministic tests from live integration checks.** Most tests use
  fake external boundaries and run locally without a provider. When the behavior
  depends on a real OpenCode server, model, GitHub page, or other service, an
  explicitly authorized smoke check may call the same production Rust prompt,
  service/runtime, and result-validation functions with the real dependency. It
  need not route through Tauri when the command handler only adapts Tauri state
  into those functions. Record a scenario/fixture identifier, model/service,
  result summary, and side effects; do not copy raw prompts into logs. A
  proposal-only flow must not be followed by ticket creation
  unless that is separately requested. Disclose costs/network use and retained
  sessions; do not log or publish prompt contents or sensitive outputs.
- **Use a Tauri runtime test only for Tauri-owned behavior.** Tauri supports Rust
  tests with a mock runtime, but native webview libraries are not executed there.
  Use this layer only when testing Tauri-specific setup/adapter behavior that
  cannot be moved below the handler. It is not visual or native-webview
  acceptance. See Tauri v2’s “Tests” guide.

Typical Rust command from the repository root:

```sh
cargo test --manifest-path app/src-tauri/Cargo.toml
```

## End-to-end tests

- WebDriver tests launch the actual app and exercise user-visible behavior
  across components. Current Tauri recommends WebdriverIO with
  `@wdio/tauri-service`; its embedded provider supports Linux. Direct
  `tauri-driver` use is also available on Linux. See Tauri v2’s “WebDriver”
  guide for Linux prerequisites and setup.
- Current service integrations can also expose Tauri-specific execution,
  command mocking, and log capture; use the official guide for setup and
  provider-specific requirements.
- Use WebDriver for repeatable interaction and assertions in the running Tauri
  WebView. Perform visual/window checks in a Wayland session; an Xvfb run uses
  X11 and does not validate this app's Wayland behavior. See [GUI testing
  guidance](gui-testing.md) for the current setup and validation status.
- Existing Node tests may exercise production frontend adapters and cross a
  real Rust/CLI contract where explicitly configured, but do not describe those
  as native WebView or visual acceptance. The [integration-test matrix](integration-test-matrix.md)
  distinguishes these levels and records current gaps.

## Choosing a validation path

Follow the behavior to the lowest layer that owns it, and state exactly which
layers ran:

The usual path is **Solid view/controller → frontend command adapter → Tauri
command handler → Rust service/domain function → store or external runtime**.
The handler is the transport/state-resolution seam, not where product behavior
belongs.

1. For Rust policy or workflow behavior, call the production Rust function or
   service directly. Inject a fake runtime for deterministic coverage; use the
   real runtime only for an explicitly authorized external integration check.
2. For Tauri command wiring, check the command inventory/DTO and the frontend
   adapter's command and payload. Do not call Tauri command handlers from tests
   just to reach behavior that belongs in Rust services.
3. For actual IPC, app-state resolution, WebView rendering, or native lifecycle,
   exercise the running Tauri app. A frontend reload does not load changed Rust
   code. Preserve the user's live app and sessions; do not restart or switch the
   verification lane unless the project workflow explicitly allows it.

For example, ticket proposal generation is owned by Rust: the command resolves
the Workspace/repository and model, then delegates prompt rendering, OpenCode
session prompting, and response validation to Rust functions. A real proposal
smoke check can exercise those production functions with the configured model
and repository without saving tickets or invoking the Tauri handler. Record the
retained proposal-session ID and confirm that no ticket-save operation ran.

## Source note

Consult Tauri v2’s “Tests,” “Mocking,” and “WebDriver” guides, and *The Rust
Programming Language*, Chapter 11, for API details and setup.
