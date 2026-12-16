//! App-owned detached PR checkouts. Never reset, clean, prune, adopt an existing
//! directory, or move a user branch. Interrupted provisioning fails closed.
//!
//! Run on a bounded blocking worker. The caller must hold its runtime-directory
//! launch lock for this entire operation and supply activity for all terminal,
//! tool, and OpenCode processes (uncertain activity counts as active). This is
//! not protection against an external editor racing Git; Git's non-forced
//! checkout and a final status check provide an additional conservative barrier.

use serde::{Deserialize, Serialize};
use std::fs;
use std::path::{Path, PathBuf};
use std::process::Command;

pub struct Request<'a> {
    pub repository: &'a Path,
    pub expected_common_dir: &'a Path,
    /// App-private directory scoped to this local repository, outside checkouts.
    pub managed_root: &'a Path,
    pub repository_name_with_owner: &'a str,
    /// Number and full head ID obtained from GitHub, not frontend arguments.
    pub number: u64,
    pub head: &'a str,
}

/// Reuse an already-checked-out PR branch only when GitHub supplied its exact
/// ref and the caller proved the base repository origin. This deliberately
/// does not inspect cleanliness or process activity: the checkout is user-owned.
/// Callers should try this before `provision`; no fallback is performed here.
pub fn reuse_matching_branch(
    request: &Request<'_>,
    head_ref_name: &str,
    head_repository: &str,
) -> Result<Option<PathBuf>, String> {
    reuse_matching_branch_after_snapshot(request, head_ref_name, head_repository, || {})
}

fn reuse_matching_branch_after_snapshot(
    request: &Request<'_>,
    head_ref_name: &str,
    head_repository: &str,
    after_snapshot: impl FnOnce(),
) -> Result<Option<PathBuf>, String> {
    if request.number == 0
        || !matches!(request.head.len(), 40 | 64)
        || !request.head.bytes().all(|byte| byte.is_ascii_hexdigit())
        || head_ref_name.is_empty()
        || head_ref_name.starts_with('-')
        || head_ref_name.contains("..")
        || head_ref_name.contains('@')
        || head_ref_name.split('/').any(|part| part.is_empty() || part.starts_with('.') || part.ends_with(".lock"))
    {
        return Err("Invalid pull request branch identity.".into());
    }
    let expected = fs::canonicalize(request.expected_common_dir)
        .map_err(|_| "Could not verify repository identity.")?;
    let repository = fs::canonicalize(request.repository)
        .map_err(|_| "Could not verify repository checkout.")?;
    let common = common_dir(&repository)?;
    let expected_origin = format!("https://github.com/{}", request.repository_name_with_owner);
    if common != expected
        || crate::normalize_github_origin(&text(&repository, &["remote", "get-url", "origin"])?).as_deref() != Some(expected_origin.as_str())
        || head_repository != request.repository_name_with_owner
    {
        return Err("Could not prove the pull request branch belongs to the selected repository.".into());
    }
    let wanted = format!("refs/heads/{head_ref_name}");
    let registry = output(&repository, &["worktree", "list", "--porcelain", "-z"])?;
    after_snapshot();
    let mut matches = Vec::new();
    let mut current: Option<PathBuf> = None;
    let mut branch = None;
    let mut head = None;
    let finish = |path: &mut Option<PathBuf>, branch: &mut Option<Vec<u8>>, head: &mut Option<Vec<u8>>, matches: &mut Vec<PathBuf>| -> Result<(), String> {
        if let Some(bytes) = path.take() {
            let value = PathBuf::from(std::str::from_utf8(bytes.as_os_str().as_encoded_bytes()).map_err(|_| "Invalid registered worktree path.")?);
            if branch.as_deref() == Some(wanted.as_bytes()) && head.as_deref() == Some(request.head.as_bytes()) {
                let canonical = fs::canonicalize(value).map_err(|_| "Could not verify matching worktree path.")?;
                if fs::canonicalize(request.repository).ok().as_ref() != Some(&repository)
                    || common_dir(&repository)? != expected
                    || common_dir(&canonical)? != expected
                    || text(&canonical, &["symbolic-ref", "--quiet", "HEAD"])? != wanted
                    || text(&canonical, &["rev-parse", "HEAD"])? != request.head
                {
                    return Err("A matching branch worktree changed during inspection.".into());
                }
                matches.push(canonical);
            }
        }
        *branch = None;
        *head = None;
        Ok(())
    };
    for field in registry.split(|byte| *byte == 0) {
        if field.starts_with(b"worktree ") {
            finish(&mut current, &mut branch, &mut head, &mut matches)?;
            current = Some(PathBuf::from(std::str::from_utf8(&field[9..]).map_err(|_| "Invalid registered worktree path.")?));
        } else if let Some(value) = field.strip_prefix(b"branch ") { branch = Some(value.to_vec()); }
        else if let Some(value) = field.strip_prefix(b"HEAD ") { head = Some(value.to_vec()); }
    }
    finish(&mut current, &mut branch, &mut head, &mut matches)?;
    match matches.len() {
        0 => Ok(None),
        1 => Ok(matches.pop()),
        _ => Err("Multiple worktrees match this pull request branch; refusing to guess.".into()),
    }
}

#[derive(Serialize, Deserialize, PartialEq, Eq)]
#[serde(deny_unknown_fields)]
struct Owner {
    common_dir: PathBuf,
    repository: String,
    number: u64,
    head: String,
}

fn git_command(path: &Path) -> Command {
    let mut command = Command::new("git");
    command
        .env("GIT_NO_REPLACE_OBJECTS", "1")
        .env("GIT_TERMINAL_PROMPT", "0")
        .env("GIT_OPTIONAL_LOCKS", "0")
        .arg("--no-lazy-fetch")
        .arg("-C")
        .arg(path)
        .args([
            "-c",
            "core.fsmonitor=false",
            "-c",
            "core.untrackedCache=false",
        ])
        .args([
            "-c",
            "submodule.recurse=false",
            "-c",
            "core.hooksPath=/dev/null",
        ]);
    command
}

fn output(path: &Path, args: &[&str]) -> Result<Vec<u8>, String> {
    crate::pull_requests::gh_api_output(git_command(path).args(args))
        .map_err(|_| "Could not safely inspect the pull request worktree.".into())
}

fn text(path: &Path, args: &[&str]) -> Result<String, String> {
    String::from_utf8(output(path, args)?)
        .map(|value| value.trim().to_owned())
        .map_err(|_| "Git returned an invalid worktree identity.".into())
}

fn common_dir(path: &Path) -> Result<PathBuf, String> {
    fs::canonicalize(text(
        path,
        &["rev-parse", "--path-format=absolute", "--git-common-dir"],
    )?)
    .map_err(|_| "Could not verify repository identity.".into())
}

fn verified_detached(path: &Path, common: &Path, head: &str) -> Result<(), String> {
    if fs::canonicalize(text(path, &["rev-parse", "--show-toplevel"])?)
        .map_err(|_| "Could not verify worktree root.")?
        != path
        || common_dir(path)? != common
        || text(path, &["rev-parse", "HEAD"])? != head
    {
        return Err("The managed worktree identity or head changed; it was left untouched.".into());
    }
    // rev-parse --abbrev-ref returns HEAD for detached checkouts; it avoids
    // treating symbolic-ref's ordinary exit code 1 as a process failure.
    if text(path, &["rev-parse", "--abbrev-ref", "HEAD"])? != "HEAD" {
        return Err("The managed worktree now owns a branch; it was left untouched.".into());
    }
    let git_dir = PathBuf::from(text(path, &["rev-parse", "--absolute-git-dir"])?);
    for name in [
        "index.lock",
        "HEAD.lock",
        "MERGE_HEAD",
        "CHERRY_PICK_HEAD",
        "REVERT_HEAD",
        "rebase-apply",
        "rebase-merge",
        "sequencer",
        "locked",
    ] {
        if git_dir.join(name).exists() {
            return Err(
                "The pull request worktree is locked or has a Git operation in progress.".into(),
            );
        }
    }
    Ok(())
}

fn clean_detached(path: &Path, common: &Path, head: &str) -> Result<(), String> {
    verified_detached(path, common, head)?;
    if !output(
        path,
        &[
            "status",
            "--porcelain=v1",
            "-z",
            "--untracked-files=all",
            "--ignored=matching",
            "--ignore-submodules=none",
        ],
    )?
    .is_empty()
    {
        return Err(
            "The pull request worktree contains local files or changes; it was left untouched."
                .into(),
        );
    }
    Ok(())
}

struct Lock(PathBuf);
impl Drop for Lock {
    fn drop(&mut self) {
        let _ = fs::remove_file(&self.0);
    }
}

/// Reuse a verified detached managed checkout without changing it, even when
/// dirty or active. Provisioning or advancing requires an idle, clean checkout;
/// an activity callback error or true result fails closed for those mutations.
/// No cleanup is attempted on failure: partial worktrees and user data survive.
pub fn provision(
    request: &Request<'_>,
    mut activity: impl FnMut(&Path) -> Result<bool, String>,
) -> Result<PathBuf, String> {
    if request.number == 0
        || !matches!(request.head.len(), 40 | 64)
        || !request.head.bytes().all(|byte| byte.is_ascii_hexdigit())
    {
        return Err("Invalid pull request number or commit ID.".into());
    }
    let expected = fs::canonicalize(request.expected_common_dir)
        .map_err(|_| "Could not verify repository identity.")?;
    let repository = fs::canonicalize(request.repository)
        .map_err(|_| "Could not verify repository checkout.")?;
    if common_dir(&repository)? != expected {
        return Err("The repository identity changed.".into());
    }
    let origin = text(&repository, &["remote", "get-url", "origin"])?;
    let expected_origin = format!("https://github.com/{}", request.repository_name_with_owner);
    if crate::normalize_github_origin(&origin).as_deref() != Some(expected_origin.as_str()) {
        return Err(
            "The repository origin no longer matches the selected GitHub repository.".into(),
        );
    }
    let root = crate::safety::canonicalize_or_resolve_missing(request.managed_root)
        .map_err(|_| "Invalid managed worktree directory.")?;
    // A managed worktree must not appear as files inside another checkout.
    let registry = output(&repository, &["worktree", "list", "--porcelain", "-z"])?;
    for field in registry.split(|byte| *byte == 0) {
        if let Some(path) = field.strip_prefix(b"worktree ") {
            let path =
                std::str::from_utf8(path).map_err(|_| "Invalid registered worktree path.")?;
            let path = crate::safety::canonicalize_or_resolve_missing(Path::new(path))
                .map_err(|_| "Could not verify registered worktree path.")?;
            if root.starts_with(path) {
                return Err("Managed worktrees must live outside existing checkouts.".into());
            }
        }
    }
    fs::create_dir_all(&root).map_err(|_| "Could not create managed worktree directory.")?;
    let home = root.join(format!("pr-{}", request.number));
    fs::create_dir_all(&home).map_err(|_| "Could not create managed pull request directory.")?;
    if fs::canonicalize(&home).map_err(|_| "Could not verify managed directory.")? != home {
        return Err("The managed directory must not be a symbolic link.".into());
    }
    let lock_path = home.join("provision.lock");
    let _file = fs::OpenOptions::new().write(true).create_new(true).open(&lock_path)
        .map_err(|_| "Pull request provisioning is already running or was interrupted; inspect its lock before retrying.")?;
    let _lock = Lock(lock_path);
    // Each immutable PR head gets its own checkout. A checkout at an older
    // head may be in use by an editor, terminal, or external process that the
    // activity callback cannot observe; never advance it in place.
    let head_home = home.join(format!("head-{}", request.head.to_ascii_lowercase()));
    let checkout = head_home.join("checkout");
    let marker = head_home.join("owner.json");
    if fs::symlink_metadata(&marker).is_ok_and(|metadata| !metadata.is_file()) {
        return Err("Invalid managed worktree ownership file.".into());
    }
    let owner = Owner {
        common_dir: expected.clone(),
        repository: request.repository_name_with_owner.to_owned(),
        number: request.number,
        head: request.head.to_ascii_lowercase(),
    };
    if !head_home.exists() {
        fs::create_dir(&head_home).map_err(|_| "Could not create managed head directory.")?;
    }
    if fs::canonicalize(&head_home).map_err(|_| "Could not verify managed head directory.")? != head_home {
        return Err("The managed head directory must not be a symbolic link.".into());
    }
    let original = if marker
        .try_exists()
        .map_err(|_| "Could not inspect worktree ownership.")?
    {
        let original = fs::read(&marker).map_err(|_| "Could not read worktree ownership.")?;
        let previous: Owner =
            serde_json::from_slice(&original).map_err(|_| "Invalid managed worktree ownership.")?;
        if previous.common_dir != owner.common_dir
            || previous.repository != owner.repository
            || previous.number != owner.number
            || previous.head != owner.head
        {
            return Err(
                "The managed worktree belongs to another repository or pull request.".into(),
            );
        }
        if fs::canonicalize(&checkout).map_err(|_| "Managed worktree is missing.")? != checkout {
            return Err("The managed checkout must not be a symbolic link.".into());
        }
        let registered = registry.split(|byte| *byte == 0).any(|field| {
            field
                .strip_prefix(b"worktree ")
                .is_some_and(|path| path == checkout.as_os_str().as_encoded_bytes())
        });
        if !registered {
            return Err("The managed checkout is no longer a registered worktree.".into());
        }
        verified_detached(&checkout, &expected, &previous.head)?;
        if previous.head == owner.head {
            // No fetch, checkout, status cleanup, or ownership write is needed.
            // The launch lock and provision lock still serialize app callers.
            if fs::read(&marker).ok().as_ref() != Some(&original) {
                return Err("Worktree ownership changed during provisioning.".into());
            }
            return Ok(checkout);
        }
        // A path is permanently bound to its head. Never repurpose a marked
        // checkout, even if it appears idle and clean.
        return Err("The managed checkout belongs to a different pull request head; it was left untouched.".into());
    } else {
        if fs::symlink_metadata(&checkout).is_ok() {
            return Err(
                "The checkout already exists without app ownership; it was left untouched.".into(),
            );
        }
        None
    };
    // A fresh head-specific path is created only after proving it is absent
    // under the provisioning lock. There can be no app-owned process using it;
    // activity probes may report unrelated/uncertain processes and must not
    // block initial creation. Existing paths still require an idle check.
    if original.is_some() && activity(&checkout)? {
        return Err("The pull request worktree has active or uncertain processes.".into());
    }
    crate::change_review::ensure_pull_request_head(&repository, request.number, &owner.head)?;
    // Fetch may take time: recheck activity, identity, and user modifications.
    if common_dir(&repository)? != expected
        || crate::normalize_github_origin(&text(&repository, &["remote", "get-url", "origin"])?)
            .as_deref()
            != Some(expected_origin.as_str())
        || (original.is_some() && activity(&checkout)?)
    {
        return Err("Repository identity or worktree activity changed during provisioning.".into());
    }
    if let Some(bytes) = &original {
        let _ = bytes;
        unreachable!("mismatched marked heads are rejected above")
    } else {
        let mut command = git_command(&repository);
        command
            .args(["worktree", "add", "--detach"])
            .arg(&checkout)
            .arg(&owner.head);
        crate::change_review::pr_fetch_with_timeout(
            &mut command,
            std::time::Duration::from_secs(30),
        )
        .map_err(|_| "Could not create the pull request worktree; partial state was retained.")?;
    }
    clean_detached(&checkout, &expected, &owner.head)?;
    let bytes = serde_json::to_vec(&owner).map_err(|_| "Could not encode worktree ownership.")?;
    if original.as_deref() != Some(bytes.as_slice()) {
        use std::io::Write;
        let mut temp = tempfile::NamedTempFile::new_in(&home)
            .map_err(|_| "Could not prepare worktree ownership.")?;
        temp.write_all(&bytes)
            .map_err(|_| "Could not write worktree ownership.")?;
        match &original {
            Some(original) if fs::read(&marker).ok().as_ref() == Some(original) => {
                temp.persist(&marker)
                    .map_err(|_| "Could not save worktree ownership.")?;
            }
            None => {
                temp.persist_noclobber(&marker)
                    .map_err(|_| "Could not save worktree ownership.")?;
            }
            _ => return Err("Worktree ownership changed during provisioning.".into()),
        }
    }
    Ok(checkout)
}

#[cfg(test)]
mod tests;
