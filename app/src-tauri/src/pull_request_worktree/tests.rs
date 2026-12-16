use super::*;

fn git(path: &Path, args: &[&str]) -> String {
    let output = Command::new("git")
        .arg("-C")
        .arg(path)
        .args(args)
        .output()
        .unwrap();
    assert!(
        output.status.success(),
        "{}",
        String::from_utf8_lossy(&output.stderr)
    );
    String::from_utf8(output.stdout).unwrap().trim().to_owned()
}

struct Fixture {
    _temp: tempfile::TempDir,
    repo: PathBuf,
    common: PathBuf,
    root: PathBuf,
    first: String,
    second: String,
}

impl Fixture {
    fn new() -> Self {
        let temp = tempfile::tempdir().unwrap();
        let repo = temp.path().join("repo");
        fs::create_dir(&repo).unwrap();
        git(&repo, &["init", "-b", "main"]);
        git(&repo, &["config", "user.name", "Test"]);
        git(&repo, &["config", "user.email", "test@example.invalid"]);
        git(
            &repo,
            &[
                "remote",
                "add",
                "origin",
                "https://github.com/example/project.git",
            ],
        );
        fs::write(repo.join("tracked"), "first\n").unwrap();
        fs::write(repo.join(".gitignore"), "ignored\n").unwrap();
        git(&repo, &["add", "."]);
        git(&repo, &["commit", "-m", "first"]);
        let first = git(&repo, &["rev-parse", "HEAD"]);
        fs::write(repo.join("tracked"), "second\n").unwrap();
        git(&repo, &["commit", "-am", "second"]);
        let second = git(&repo, &["rev-parse", "HEAD"]);
        let common = fs::canonicalize(repo.join(".git")).unwrap();
        let root = temp.path().join("managed");
        Self {
            _temp: temp,
            repo,
            common,
            root,
            first,
            second,
        }
    }
    fn request<'a>(&'a self, head: &'a str) -> Request<'a> {
        Request {
            repository: &self.repo,
            expected_common_dir: &self.common,
            managed_root: &self.root,
            repository_name_with_owner: "example/project",
            number: 7,
            head,
        }
    }
    fn initial(&self) -> PathBuf {
        provision(&self.request(&self.first), |_| Ok(false)).unwrap()
    }
}

#[test]
fn provisions_each_head_separately_without_touching_other_checkouts() {
    let fixture = Fixture::new();
    let other = fixture._temp.path().join("other");
    let output = Command::new("git")
        .arg("-C")
        .arg(&fixture.repo)
        .args(["worktree", "add", "-b", "other"])
        .arg(&other)
        .arg(&fixture.first)
        .output()
        .unwrap();
    assert!(output.status.success());
    fs::write(other.join("tracked"), "user work").unwrap();
    fs::write(fixture.repo.join("tracked"), "primary work").unwrap();
    let checkout = fixture.initial();
    assert_eq!(
        git(&checkout, &["rev-parse", "--abbrev-ref", "HEAD"]),
        "HEAD"
    );
    assert_eq!(
        fs::read_to_string(checkout.join("tracked")).unwrap(),
        "first\n"
    );
    assert_eq!(
        provision(&fixture.request(&fixture.first), |_| Ok(false)).unwrap(),
        checkout
    );
    let second = provision(&fixture.request(&fixture.second), |_| Ok(false)).unwrap();
    assert_ne!(second, checkout);
    assert_eq!(git(&checkout, &["rev-parse", "HEAD"]), fixture.first);
    assert_eq!(git(&second, &["rev-parse", "HEAD"]), fixture.second);
    assert_eq!(git(&fixture.repo, &["rev-parse", "main"]), fixture.second);
    assert_eq!(git(&other, &["rev-parse", "HEAD"]), fixture.first);
    assert_eq!(
        fs::read_to_string(other.join("tracked")).unwrap(),
        "user work"
    );
    assert_eq!(
        fs::read_to_string(fixture.repo.join("tracked")).unwrap(),
        "primary work"
    );
}

#[test]
fn reuses_exact_matching_branch_with_local_edits_without_mutation() {
    let fixture = Fixture::new();
    let path = fixture._temp.path().join("existing-pr");
    let result = Command::new("git").arg("-C").arg(&fixture.repo)
        .args(["worktree", "add", "-b", "feature/review"])
        .arg(&path).arg(&fixture.first).output().unwrap();
    assert!(result.status.success());
    fs::write(path.join("tracked"), "keep my edits").unwrap();
    let request = fixture.request(&fixture.first);
    assert_eq!(reuse_matching_branch(&request, "feature/review", "example/project").unwrap(), Some(fs::canonicalize(&path).unwrap()));
    assert_eq!(fs::read_to_string(path.join("tracked")).unwrap(), "keep my edits");
    assert!(reuse_matching_branch(&request, "feature/review", "other/project").is_err());
    assert_eq!(reuse_matching_branch(&request, "other", "example/project").unwrap(), None);
}

#[test]
fn reuse_rejects_branch_switched_to_another_ref_at_same_commit_after_registry_snapshot() {
    let fixture = Fixture::new();
    let path = fixture._temp.path().join("existing-pr");
    let result = Command::new("git").arg("-C").arg(&fixture.repo)
        .args(["worktree", "add", "-b", "feature/review"])
        .arg(&path).arg(&fixture.first).output().unwrap();
    assert!(result.status.success());
    git(&path, &["branch", "same-commit"]);

    let request = fixture.request(&fixture.first);
    let error = reuse_matching_branch_after_snapshot(&request, "feature/review", "example/project", || {
        git(&path, &["checkout", "same-commit"]);
        assert_eq!(git(&path, &["rev-parse", "HEAD"]), fixture.first);
    }).unwrap_err();
    assert!(error.contains("changed during inspection"));
    assert_eq!(git(&path, &["symbolic-ref", "--quiet", "HEAD"]), "refs/heads/same-commit");
}

#[test]
fn uncertain_or_dirty_old_head_is_preserved_while_latest_head_gets_own_checkout() {
    let fixture = Fixture::new();
    let old = fixture.initial();
    fs::write(old.join("tracked"), "active user work").unwrap();
    let latest = provision(&fixture.request(&fixture.second), |_| Ok(false)).unwrap();
    assert_ne!(old, latest);
    assert_eq!(git(&old, &["rev-parse", "HEAD"]), fixture.first);
    assert_eq!(fs::read_to_string(old.join("tracked")).unwrap(), "active user work");
    assert_eq!(git(&latest, &["rev-parse", "HEAD"]), fixture.second);
    assert_eq!(provision(&fixture.request(&fixture.second), |_| Err("unknown".into())).unwrap(), latest);
}

#[test]
fn fresh_head_checkout_does_not_require_activity_probe_to_be_certain() {
    let fixture = Fixture::new();
    let checkout = provision(&fixture.request(&fixture.second), |_| Err("uncertain".into()))
        .unwrap();
    assert_eq!(git(&checkout, &["rev-parse", "HEAD"]), fixture.second);
}

#[test]
fn mismatched_head_marker_is_rejected_without_advancing_checkout() {
    let fixture = Fixture::new();
    let checkout = fixture.initial();
    let marker = fixture.root.join(format!("pr-7/head-{}/owner.json", fixture.first));
    let mut owner: serde_json::Value = serde_json::from_slice(&fs::read(&marker).unwrap()).unwrap();
    owner["head"] = fixture.second.clone().into();
    fs::write(&marker, serde_json::to_vec(&owner).unwrap()).unwrap();

    assert!(provision(&fixture.request(&fixture.first), |_| panic!("must reject marker"))
        .is_err());
    assert_eq!(git(&checkout, &["rev-parse", "HEAD"]), fixture.first);
}

#[test]
fn preserves_tracked_untracked_ignored_and_staged_user_changes() {
    for name in ["tracked", "untracked", "ignored", "staged"] {
        let fixture = Fixture::new();
        let checkout = fixture.initial();
        fs::write(checkout.join(name), "user work").unwrap();
        if name == "staged" {
            git(&checkout, &["add", "staged"]);
        }
        let marker = fixture.root.join(format!("pr-7/head-{}/owner.json", fixture.first));
        let ownership = fs::read(&marker).unwrap();
        let status = git(&checkout, &["status", "--porcelain=v1", "--ignored"]);
        assert_eq!(
            provision(&fixture.request(&fixture.first), |_| {
                panic!("no-op reuse must not require idle processes")
            })
            .unwrap(),
            checkout,
            "{name}"
        );
        assert_eq!(fs::read(&marker).unwrap(), ownership);
        assert_eq!(
            git(&checkout, &["status", "--porcelain=v1", "--ignored"]),
            status
        );
        let newer = provision(&fixture.request(&fixture.second), |_| Ok(false)).unwrap();
        assert_ne!(newer, checkout, "{name}");
        assert_eq!(git(&checkout, &["rev-parse", "HEAD"]), fixture.first);
        assert_eq!(
            fs::read_to_string(checkout.join(name)).unwrap(),
            "user work"
        );
    }
}

#[test]
fn reuses_active_or_uncertain_matching_worktrees_and_separates_heads() {
    let fixture = Fixture::new();
    let checkout = fixture.initial();
    assert_eq!(
        provision(&fixture.request(&fixture.first), |_| Ok(true)).unwrap(),
        checkout
    );
    assert_eq!(
        provision(
            &fixture.request(&fixture.first),
            |_| Err("uncertain".into())
        )
        .unwrap(),
        checkout
    );
    let newer = provision(&fixture.request(&fixture.second), |_| Ok(false)).unwrap();
    assert_ne!(newer, checkout);
    assert_eq!(provision(&fixture.request(&fixture.second), |_| Err("uncertain".into())).unwrap(), newer);
    assert_eq!(git(&checkout, &["rev-parse", "HEAD"]), fixture.first);
}

#[test]
fn refuses_user_branch_local_commits_locks_and_git_operations() {
    for mode in ["branch", "commit", "locked", "merge"] {
        let fixture = Fixture::new();
        let checkout = fixture.initial();
        match mode {
            "branch" => {
                git(&checkout, &["checkout", "-b", "user-branch"]);
            }
            "commit" => {
                git(&checkout, &["commit", "--allow-empty", "-m", "user work"]);
            }
            "locked" => {
                let output = Command::new("git")
                    .arg("-C")
                    .arg(&fixture.repo)
                    .args(["worktree", "lock"])
                    .arg(&checkout)
                    .output()
                    .unwrap();
                assert!(output.status.success());
            }
            "merge" => {
                let admin = git(&checkout, &["rev-parse", "--absolute-git-dir"]);
                fs::write(Path::new(&admin).join("MERGE_HEAD"), &fixture.second).unwrap();
            }
            _ => unreachable!(),
        }
        let before = git(&checkout, &["rev-parse", "HEAD"]);
        assert!(
            provision(&fixture.request(&fixture.first), |_| Ok(true)).is_err(),
            "no-op reuse must still verify ownership, detachment, and Git operations: {mode}"
        );
        let newer = provision(&fixture.request(&fixture.second), |_| Ok(false)).unwrap();
        assert_ne!(newer, checkout, "{mode}");
        assert_eq!(git(&checkout, &["rev-parse", "HEAD"]), before);
    }
}

#[test]
fn reuse_rejects_changed_ownership_registration_and_provision_lock() {
    for mode in ["owner", "registration", "lock"] {
        let fixture = Fixture::new();
        let checkout = fixture.initial();
        let home = fixture.root.join("pr-7");
        match mode {
            "owner" => {
                let marker = home.join(format!("head-{}/owner.json", fixture.first));
                let mut owner: Owner = serde_json::from_slice(&fs::read(&marker).unwrap()).unwrap();
                owner.number = 8;
                fs::write(marker, serde_json::to_vec(&owner).unwrap()).unwrap();
            }
            "registration" => {
                let admin = git(&checkout, &["rev-parse", "--absolute-git-dir"]);
                fs::remove_dir_all(admin).unwrap();
            }
            "lock" => fs::write(home.join("provision.lock"), "busy").unwrap(),
            _ => unreachable!(),
        }
        assert!(
            provision(&fixture.request(&fixture.first), |_| Ok(true)).is_err(),
            "{mode}"
        );
        assert_eq!(
            fs::read_to_string(checkout.join("tracked")).unwrap(),
            "first\n"
        );
    }
}

#[test]
fn separate_head_provisioning_serializes_other_launches_and_preserves_changes() {
    let fixture = Fixture::new();
    let checkout = fixture.initial();
    let marker = fixture.root.join(format!("pr-7/head-{}/owner.json", fixture.first));
    let ownership = fs::read(&marker).unwrap();
    let newer = provision(&fixture.request(&fixture.second), |_| {
        // Even no-op reuse cannot bypass an in-flight provisioning operation.
        assert!(provision(&fixture.request(&fixture.first), |_| Ok(false)).is_err());
        Ok(false)
    }).unwrap();
    assert_eq!(git(&checkout, &["rev-parse", "HEAD"]), fixture.first);
    assert_eq!(fs::read(&marker).unwrap(), ownership);
    assert_eq!(git(&newer, &["rev-parse", "HEAD"]), fixture.second);
    assert_eq!(
        fs::read_to_string(checkout.join("tracked")).unwrap(),
        "first\n"
    );
}

#[test]
fn refuses_changed_identity_origin_and_unowned_directories() {
    let fixture = Fixture::new();
    let unrelated = Fixture::new();
    let mut request = fixture.request(&fixture.first);
    request.expected_common_dir = &unrelated.common;
    assert!(provision(&request, |_| Ok(false)).is_err());
    git(
        &fixture.repo,
        &[
            "remote",
            "set-url",
            "origin",
            "https://github.com/another/project",
        ],
    );
    assert!(provision(&fixture.request(&fixture.first), |_| Ok(false)).is_err());
    git(
        &fixture.repo,
        &[
            "remote",
            "set-url",
            "origin",
            "https://github.com/example/project",
        ],
    );
    let checkout = fixture.root.join(format!("pr-7/head-{}/checkout", fixture.first));
    fs::create_dir_all(&checkout).unwrap();
    fs::write(checkout.join("mine"), "user work").unwrap();
    assert!(provision(&fixture.request(&fixture.first), |_| Ok(false)).is_err());
    assert_eq!(
        fs::read_to_string(checkout.join("mine")).unwrap(),
        "user work"
    );
}

#[test]
fn refuses_nested_managed_root_and_invalid_ids_without_mutation() {
    let fixture = Fixture::new();
    let nested = fixture.repo.join("managed");
    let mut request = fixture.request(&fixture.first);
    request.managed_root = &nested;
    assert!(provision(&request, |_| Ok(false)).is_err());
    assert!(!nested.exists());
    for head in ["HEAD", "--help", "abc"] {
        assert!(provision(&fixture.request(head), |_| Ok(false)).is_err());
    }
    assert!(!fixture.root.exists());
}

#[test]
fn shared_fetch_gets_exact_fork_ref_without_updating_refs_or_fetch_head() {
    let fixture = Fixture::new();
    let local = fixture._temp.path().join("fetch-target");
    let result = Command::new("git")
        .args(["clone", "--no-local"])
        .arg(&fixture.repo)
        .arg(&local)
        .output()
        .unwrap();
    assert!(result.status.success());
    // Add a PR head only after cloning, so target really needs to fetch it.
    fs::write(fixture.repo.join("tracked"), "new PR head\n").unwrap();
    git(&fixture.repo, &["commit", "-am", "PR head"]);
    let new_head = git(&fixture.repo, &["rev-parse", "HEAD"]);
    git(
        &fixture.repo,
        &["update-ref", "refs/pull/7/head", &new_head],
    );
    let branches = git(&local, &["show-ref"]);
    fs::write(local.join(".git/FETCH_HEAD"), "preserve fetch metadata\n").unwrap();
    crate::change_review::ensure_pull_request_head(&local, 7, &new_head).unwrap();
    assert_eq!(git(&local, &["show-ref"]), branches);
    assert_eq!(
        fs::read_to_string(local.join(".git/FETCH_HEAD")).unwrap(),
        "preserve fetch metadata\n"
    );
    assert_eq!(git(&local, &["rev-parse", "HEAD"]), fixture.second);
    // Fetching a valid PR ref cannot satisfy an unrelated claimed immutable ID.
    assert!(crate::change_review::ensure_pull_request_head(&local, 7, &"a".repeat(40)).is_err());
}

#[cfg(unix)]
#[test]
fn provisioning_does_not_execute_checkout_hooks() {
    use std::os::unix::fs::PermissionsExt;
    let fixture = Fixture::new();
    let flag = fixture._temp.path().join("hook-ran");
    let hook = fixture.common.join("hooks/post-checkout");
    fs::write(&hook, format!("#!/bin/sh\ntouch '{}'\n", flag.display())).unwrap();
    fs::set_permissions(&hook, fs::Permissions::from_mode(0o755)).unwrap();
    fixture.initial();
    provision(&fixture.request(&fixture.second), |_| Ok(false)).unwrap();
    assert!(!flag.exists());
}
