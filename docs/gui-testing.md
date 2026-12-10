# GUI Testing

For a concise overview of Rust unit tests, frontend command-contract tests, and
Tauri end-to-end options, see [Tauri Testing Cliff Notes](tauri-testing-notes.md).

## Highlights

- **System logic:** implement and test it in Rust services/functions below Tauri handlers. Frontend tests cover the command adapter and its view behavior; they do not execute Rust or Tauri IPC.
- **WebView E2E:** use Tauri's WebDriver integration for automated interaction and assertions against the running app. It is not configured in this repository yet.
- **Visual acceptance:** inspect the app in a Wayland session. Xvfb exercises X11 and does not establish Wayland behavior.
- **Current validation:** no visual acceptance was completed in this session. The app process was running, but the captured desktop showed a locked KeePass dialog rather than the app, so no UI result is claimed.

## Automated tests

Keep behavior independent from the GUI. Rust owns application rules, validation,
state transitions, persistence, and process ownership. Keep Tauri command
handlers thin: resolve Tauri-owned state, delegate to the production Rust
service/function, and return its result. For each command:

- Rust unit/integration tests call production functions/services to cover
  behavior and validation, and cover serialized response/error DTO shapes.
- Frontend unit tests cover the invoked command name and payload, and how the
  frontend maps returned data and errors into the view.
- Command-inventory/contract tests ensure the frontend adapter, request/response
  DTO, and registered Tauri command inventory agree. They do not prove that a
  native IPC call ran.
- For behavior involving a real provider or service, use an explicitly
  authorized integration smoke check against the production Rust path, not a
  Tauri-handler test. Record a scenario/fixture identifier, configured
  dependency, result summary, retained resources, and whether persistence
  occurred. Avoid recording raw prompts or other sensitive output in logs.
- Exercise the actual running Tauri app only when validating Tauri-owned state
  resolution, IPC, WebView, or native lifecycle. A UI reload does not reload Rust
  changes; preserve the existing live app and sessions.

Deterministic Rust and frontend tests are the primary checks for application
logic and adapter contracts. Keep them independent of a running desktop or
provider. Use separate opt-in live checks for real external integrations, and do
not describe those as native IPC or visual acceptance.

## Wayland visual checks

Run the built or development app in the target Wayland session when reviewing
layout, rendered content, terminal behavior, window visibility, tray actions, or
application lifecycle. Reuse the existing `npm run live --prefix app` runtime;
bring its native window to the foreground without restarting the app or sessions.

When a window appears missing, first determine whether it is covered by another
application. Do not treat an empty screenshot from a shared desktop as evidence
of an application failure. Record the compositor, exact interaction, observed
result, and any occlusion when reporting a manual check.

For UI changes, inspect the full affected screen at the default and selected
states, during loading when applicable, when empty, and with relevant popups
open. Check supported narrow and wide window sizes; verify labels, row heights,
list patterns, navigation spacing, and that popups do not shift page content.
Treat screenshots as evidence for finding defects, not as acceptance by
themselves: correct visible inconsistencies and repeat the checks. Finish with
the actual app in native Wayland; browser screenshots do not establish native
appearance.

## Display and automation notes

The earlier Xvfb runner was removed because it forced GTK onto X11 and did not
exercise this Wayland application. A private headless Weston compositor was
considered but not completed or validated. These facts do not rule out adding a
Wayland-capable automated test setup; validate its compositor and WebView
behavior before treating it as acceptance coverage. Keep automated WebDriver
assertions distinct from visual review and from Rust/frontend unit tests.
