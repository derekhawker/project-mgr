# Repositories

Open this unified Settings section from the **Repositories** sidebar shortcut or from **Settings > Repositories**. Both entry points render the same Settings sidebar with Repositories selected and the **Settings / Repositories** breadcrumb. Keep
repository rows off persistent navigation.
Use persistent navigation to leave the page; do not add a Back button.
The navigation control keeps its visible **Repositories** label and uses the
shared decorative SVG folder, not a Unicode menu symbol.

Use the shared page masthead pattern: a consistent 28px light-grey `torOSPage`
heading bar (2px radius, no border) aligned with the sidebar switcher, containing
only the destination type and current name separated by `/`. On this page, show
the nested **Settings / Repositories** breadcrumb. Keep
descriptions and page actions in the content area, not in the masthead, and
place the top action row on the shared `pageActionBar` origin with other
destination pages. Give the form and directory group cards a subtly raised gray surface
with a shallow layered shadow instead of visible outlines. Separate content
areas with spacing. Center the content cards and cap them at 1000px; keep the
masthead full-width. The tree remains a Docs-style directory tree. For catalogs
with at most 20 entries, retain existing grouping: compatible scan roots may
combine at their shortest shared parent when they contain at most five
repositories, and child folders with at most five repositories may collapse
into their parent. For catalogs above 20 entries, never combine scan roots or
collapse child folders. Count disabled repositories toward the threshold,
regardless of search. Sort sibling roots, folders, and repositories by
case-insensitive name. Keep search sticky on this page; match repository names
and full paths case-insensitively, showing matching repositories and their
ancestor folders only. Do not promote empty ancestors such as `/home` or `/tmp`
above the data-bearing directory. Render actual folders
with folder icons, but repository rows without icons. Bold repo names and keep
their paths visible, wrapping when needed. Reserve
C64-inspired lavender/cyan for selected and focus states. Native picker
behavior is unchanged. Verify appearance on Wayland.

Repository rows show an enable checkbox before a bold repository name and a
muted path separated by an em dash, wrapping as needed. In normal mode the
delete trash icon trails the row; in delete mode the leading checkbox selects
the repository and a trailing status label shows Enabled or Disabled. The
delete icon enters multi-select mode with that repository selected. A delete-mode
action bar above the list shows the selection summary, Cancel, and a danger
**Delete selected (n)** button with a trash icon; confirmation shows a separate
danger **Confirm delete** action. Deletion soft-deletes catalog entries only:
repository files and existing workspace associations remain untouched, and
scans must not rediscover a soft-deleted repository at that same canonical
path. A different path is a distinct catalog entry.

Page, form, and repository-group insets and gaps use the shared whole-CSS-pixel
[spacing weights](../../app/packages/ui-lib/spacing.md).

The toolbar keeps **Add directories** as the primary action at the left with its
folder icon before the label. On the right, a 260px search field is followed by
a labeled **Refresh** action. The Repository library location stays in its own
card with an inline save error. Operation failures appear in one error banner
beneath the page heading; loading, progress, and completion notices stay
neutral status text. Opening Repositories must still show the page if loading
its contents fails, with the failure in the page banner so the user can recover
or navigate away.

## Discovered repositories

- **Add directories** opens the native multi-folder picker.
- Broad scans prune common dependency/build/output directory names (for example
  `node_modules`, `target`, `dist`, `build`, and `release`) below the selected
  root. The selected root itself remains eligible. Linked worktrees and
  submodules are not cataloged; independent separate-Git-dir checkouts may be.
- Saved-root scans run asynchronously during startup rather than delaying
  application startup or the page.
- Show the configurable **Repository library location** on this page. The user
  can type an absolute path or choose a folder; save edits after five seconds
  without changes and immediately when the field loses focus. Rust validates
  and persists each saved value.
  This is where the app keeps managed base checkouts, not a replacement for the
  existing source checkouts shown below.
- For catalogs up to 20 entries, apply the existing scan-root and child-folder
  grouping rules described above. Above 20, preserve all saved roots and child
  folders without collapsing them. Disabled entries count toward the threshold;
  filtering does not.
- Sort each sibling level case-insensitively by displayed name. Sticky search
  matches repository names and full paths case-insensitively and retains folder
  ancestors required to reach each matching repository.
- Scan every saved directory at startup. Never scan the configured OpenCode
  Projects area, including when a saved scan root is one of its ancestors. The
  configured repository library is eligible for scanning, including when it or
  a directory beneath it is selected.
- Deduplicate by verified repository identity and canonical path. If saved roots
  overlap, show each repository once under its most-specific matching root
  before applying the display grouping above.

## Repositories

- Give each discovered repository one checkbox. Checked repositories are
  enabled and available to New-work proposals; unchecking disables the repo
  without deleting its directory or catalog entry.
- Enabled/disabled decisions persist across startup scans.
- Keep each repository's full path visible so duplicate names can be distinguished.

The enabled repository list is supplied to the initial New-work proposal as
verified working-directory context. The original user prompt remains unchanged.
Adding a directory never automatically attaches every discovered repository
to a workspace.
