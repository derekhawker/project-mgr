# Quick Requests

The full-list search field and action buttons use shared UI controls with compact
gray styling and the shared whole-CSS-pixel
[spacing weights](../../app/packages/ui-lib/spacing.md) for page and row insets
and control gaps. Verify appearance on Wayland.

## Navigation

- Quick Requests are the top section of the persistent left navigation, above
  all workspaces and tasks.
- Keep **Quick Requests** as a static section heading. Place a separate compact
  chevron-only button beside it to open the complete list. Recent requests use the same compact
  navigation-link styling as workspace entries and have no per-row Delete
  control.
- Keep the Settings group (gear action, Ports, Repositories) and **New work**
  pinned in the navigation while the workspace/ticket list scrolls; the gear
  opens Models and the Ports and Repositories shortcuts open the same unified
  Settings sections with the Settings sidebar. Open the New work menu upward as
  an overlay so it does not move the pinned button or surrounding navigation
  content.
- Quick Request proposal generation uses the configured **Proposal model** from
  **Settings > Models**. The review step's **Session model** selector applies
  only to the created session.
- Show Quick Requests created within the last 24 hours in the recent navigation
  list. Older requests remain available in the complete Quick Requests list.
- Highlight the selected Quick Request in the recent list. Opening another
  request moves the highlight even when the list records have not changed;
  selecting a Workspace or deleting the selected request clears it.
- Quick Requests are tasks under the special Quick Requests workspace. Each
  uses the directory chosen or resolved for that request; when no registered repository
  is identified, use the shared folder named **Quick Requests** directly under
  the configured OpenCode Projects root. This is a special shared project
  folder, not a folder in the system temporary directory or an individual
  request home.

## Full-list screen

Use the shared title-only masthead **Quick Requests**. Keep page actions
directly below it in the content area on the shared `pageActionBar` origin;
do not reserve an empty message row or add extra top/left padding above the
action row. Show all retained Quick Requests, including those
older than 24 hours, newest first. Group them into **Last 48 hours**, **Last 7
days**, and **Older**. These are mutually exclusive rolling windows measured from
the current time: 0–48 hours, over 48 hours through 7 days, and over 7 days.
Keep all three group headings visible while filtering, including groups with no
matches. Use compact, flat rows with subtle bottom separators, aligned columns,
and restrained spacing, following the Workspace Tickets list treatment. Draw a
bottom border at every group boundary, including groups with no matching rows.
Each row shows the Quick Request title, its creation date, a folder-icon **Open** button,
and an icon-only Delete action. Format dates in local time without a year for the
current year; include the year otherwise. Activating a row's Delete action enters
bulk-delete mode with that row checked; checkboxes appear on every row and a
danger-styled **Delete selected** button appears above the list. Confirm once
before deleting all checked requests.
Cancel exits the mode without deleting anything. Keep spacing compact
throughout the application; avoid large padding around navigation links, list
rows, and controls. Provide a search field above the groups. Search matches the
Quick Request title (task name) using a case-insensitive literal substring; leading and
trailing query whitespace is ignored, and an empty or whitespace-only query
shows every retained request. Keep matching in the full-list view only. When a
non-empty query has no matches, show **No Quick Requests match your search.**
Clearing the field restores all rows. Preserve the query and show it in the field
when navigating away and returning to the full list. Search does not change or
persist records.
After a confirmed deletion, remove the request from both the full list and
recent navigation. If it was selected, keep the full-list destination visible.
This is the full Quick Requests destination, not a
separate generic History destination.

The application lists Quick Request records from its management store. The task
name is a model-generated summary of fewer than 15 words; it supplies the
displayed title. For legacy records with a generic `Quick Request` task name,
display the first 14 words of the original prompt as a fallback title. Creation
time also comes from the task record. The app retains the
original prompt in the dedicated Quick Request prompt record for other product
flows. It does not read OpenCode's private database or copy the conversation
transcript into application storage.

The full-list destination has no Back button. The persistent navigation remains
available for leaving the destination.

```text
┌ Quick Requests ───────────────────────────────────────────────┐
│ Quick Requests                         [New Quick Request]   │
│ [Search Quick Request titles…]                              │
│ Last 48 hours                                                │
│ Chord diagram ideas            Jun 12  [folder]       [trash] │
│ Last 7 days                                                  │
│ Compare API approaches         Jun 10  [folder]       [trash] │
│ Older                                                        │
│ Review dependency update   May 14, 2025  [folder]     [trash] │
└───────────────────────────────────────────────────────────────┘
```

The full list is a navigable destination, not a modal or a permanent split pane.
It replaces the current main-area destination without resizing the fixed app
shell. The persistent navigation returns to the list without closing the terminal.

## Opening a Quick Request

- Selecting a Quick Request opens its own page in the main work area. Keep the
  left navigation and app shell visible. Start with the shared title-only
  masthead **Quick Requests / <name>**. The terminal fills the remaining height
  in that work area, using the workspace terminal's sizing behavior. Keep the
  window chrome and left navigation visible.
- The Quick Request page has no workspace/task toolbar, **+ Task**, session
  tabs, prompt, or page-level terminal controls. Show zero tabs on this page.
- Select the request immediately and show a temporary loading status while its
  terminal restores. Keep a restore failure visible without reverting to the
  previous selection.
- Navigation returns to the full Quick Requests list without closing the terminal or
  stopping its process. The Quick Request terminal page can be reopened.
- The recent navigation list is limited to the last 24 hours. Older requests
  remain reachable through the full Quick Requests list.

The full Quick Requests list does not enable the separate generic History menu;
regular work history remains deferred.

## New Quick Request action

The navigation **New work** dropdown offers **Workspace**, **Task** when a
regular workspace is selected, and **Quick Request**. The full-list page also
has a **New Quick Request** action that starts this same flow directly.

Choose **Quick Request** from the dropdown. Quick Request
creation resolves a working directory from the user's explicit choice or the
app's registered repository catalog; the user confirms the directory.
The initial modal shows the default path in an editable field above the prompt,
with a folder picker. A typed or chosen existing directory applies only to that
request and is the only directory permitted in the proposal. When the default is
unchanged, the proposal may choose a matching enabled repository. Review allows
typing a path, choosing a folder, or resetting to the shared default.
If no registered repository is identified, use the shared **Quick Requests**
folder under the configured OpenCode Projects root. This step does not rewrite
or reinterpret the user's prompt. Starting the request
opens its terminal page and sends the original prompt. Use
**prompt** for the user's text, not “request” as a generic product type. See
[New Work](screen-new-work.md).

Quick Request rows have Open and Delete icon actions. Confirm bulk deletion. This
removes the request, prompt, and session association from the application and
closes its attached terminal; the OpenCode conversation remains in OpenCode.
Do not show dismiss, promote, retry, or other per-row buttons.
