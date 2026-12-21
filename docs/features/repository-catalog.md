# Browse repositories

## Context and entry

The existing app's top navigation opens **Repositories**, where saved scan
directories and catalog entries are displayed. Search matches repository name
or full path case-insensitively, and each row shows whether the repository is
enabled. See `app/src/views/directories/RepositoryDirectories.tsx`,
`RepositoryRow.tsx` and `docs/application-workflows.md` § 7.

## Current Go implementation

Open **Repositories** from the application navigation to read active catalog
entries and their enabled state. The catalog is presented as a directory tree
built from saved scan directories: small groups share a collapsed root, folders
with five or fewer repositories merge into their parent, catalogs over twenty
entries preserve saved roots and folder structure, and siblings sort
case-insensitively. Each saved root and folder discloses independently. Search
matches repository name or full path case-insensitively while retaining the
ancestor folders needed to show matches. **Refresh** rereads SQLite without
clearing search or scanning Git.

The tree uses one fixed indent per level. Folder rows show a disclosure chevron,
folder icon, and label; repository rows reserve the same icon column for their
checkbox, so folder icons and checkboxes align at each level and labels share
one text column. Toggling a repository's enabled checkbox updates the
management store's disallowed list transactionally and reflects the change
optimistically while all toggle controls are disabled. On success the catalog
is reread quietly without replacing the loaded tree; on failure the checkbox
rolls back and an inline message reports the error. Repository files are never
touched.

The **Repository library location** field reads the saved
`repository_library_root` setting, defaulting to
`~/OpenCode Projects/Repositories/`. Editing or choosing a folder validates and
saves the path through the settings store, with status and error text in a
reserved message line.

**Add directories** opens the native folder picker. A background scan walks
selected roots without following child directory symlinks or entering the
configured OpenCode Projects directory, prunes dependency/build directories,
stops at Git markers, verifies each independent repository root with Git, skips
disallowed and soft-deleted paths, and catalogs only verified results. It adds
the saved scan directory after a successful walk, and retires missing catalog
entries only for a completely scanned root with no failed candidate. Missing
rows are soft-deleted, not removed from disk.

Repository rows support soft-delete multi-select and deletion-mode actions,
and the toolbar keeps **Add directories** primary at the left with search and
labeled **Refresh** on the right. Soft-delete and URL-cloning flows are
implemented in the Go preview candidate alongside the latest UI corrections;
native visual and usability validation remains pending.

## Verification

Isolated fixture checks cover grouping thresholds, folder collapse disclosure
data, search ancestor retention, catalog updates, exclusions, pruned subtrees,
linked/soft-deleted skips, retirement, and failed-candidate safety. Native
visual and interaction review with the running preview remains pending.
