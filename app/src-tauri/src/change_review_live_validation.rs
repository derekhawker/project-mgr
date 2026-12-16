//! Explicit, read-only validation against a real GitHub pull request.
//!
//! Set `RUN_CHANGE_REVIEW_LIVE_VALIDATION=1`, `CHANGE_REVIEW_PR_NUMBER`,
//! `CHANGE_REVIEW_BASE_OID`, `CHANGE_REVIEW_HEAD_OID`, and
//! `CHANGE_REVIEW_REPO_ROOT`, then run:
//! `cargo test --lib change_review_live_validation::live_pr_matches_git -- --exact`.
//! The test validates GitHub metadata and inspects immutable PR objects already
//! present in the repository. It never fetches, checks out, or changes worktrees.

#[cfg(test)]
#[test]
fn live_pr_matches_git() {
    use std::{collections::BTreeSet, path::Path, process::Command};

    use crate::change_review::review_pull_request;

    if std::env::var("RUN_CHANGE_REVIEW_LIVE_VALIDATION").as_deref() != Ok("1") {
        eprintln!("skipped live PR validation; set RUN_CHANGE_REVIEW_LIVE_VALIDATION=1 to opt in");
        return;
    }
    let required = |name: &str| std::env::var(name).unwrap_or_else(|_| panic!("missing {name}"));
    let number = required("CHANGE_REVIEW_PR_NUMBER").parse::<u64>().expect("invalid PR number");
    let base = required("CHANGE_REVIEW_BASE_OID");
    let head = required("CHANGE_REVIEW_HEAD_OID");
    let root = Path::new(&required("CHANGE_REVIEW_REPO_ROOT")).canonicalize().expect("invalid repository root");
    assert!(number > 0);
    for oid in [&base, &head] {
        assert!(matches!(oid.len(), 40 | 64) && oid.bytes().all(|b| b.is_ascii_hexdigit()), "invalid commit oid");
    }

    // All external commands have a deadline. Suppress stderr: transport and
    // authentication diagnostics may contain sensitive information.
    let run_output = |program: &str, args: &[&str], cwd: &Path| {
        Command::new("timeout").arg("30s").arg(program).args(args)
            .current_dir(cwd).env("GIT_NO_LAZY_FETCH", "1").env("GH_PROMPT_DISABLED", "1")
            .env("GIT_TERMINAL_PROMPT", "0").output().expect("could not start bounded command")
    };
    let run = |program: &str, args: &[&str], cwd: &Path| {
        let output = run_output(program, args, cwd);
        assert!(output.status.success(), "bounded {program} command failed");
        output.stdout
    };
    let repo = String::from_utf8(run("gh", &["repo", "view", "--json", "nameWithOwner", "--jq", ".nameWithOwner"], &root)).expect("invalid gh repo metadata");
    let repo = repo.trim();
    assert!(!repo.is_empty(), "gh did not identify the repository");
    let number_arg = number.to_string();
    let metadata = String::from_utf8(run("gh", &["pr", "view", &number_arg, "--repo", repo, "--json", "number,baseRefOid,headRefOid", "--jq", "[.number,.baseRefOid,.headRefOid]|@tsv"], &root)).expect("invalid PR metadata");
    let fields = metadata.trim().split('\t').collect::<Vec<_>>();
    assert_eq!(fields, [number_arg.as_str(), base.as_str(), head.as_str()], "explicit PR identity does not match current GitHub metadata");

    let root_text = root.to_str().expect("non-UTF8 repository path");
    // The production review path may fetch missing commits. Preflight exact
    // immutable objects with lazy fetch disabled so this proof never fetches.
    for oid in [&base, &head] {
        let object = format!("{oid}^{{commit}}");
        let available = run_output("git", &["--no-lazy-fetch", "-C", root_text, "cat-file", "-e", &object], &root);
        if !available.status.success() {
            eprintln!("skipped live PR validation; immutable PR commit is not locally available (no fetch attempted)");
            return;
        }
    }
    let merge_base = String::from_utf8(run("git", &["--no-lazy-fetch", "-C", root_text, "merge-base", &base, &head], &root))
        .expect("invalid merge base").trim().to_owned();
    let expected_paths = run("git", &["--no-lazy-fetch", "-C", root_text, "diff", "--name-only", "-z", "--no-renames", &merge_base, &head, "--"], &root)
            .split(|byte| *byte == 0).filter(|path| !path.is_empty())
            .map(|path| String::from_utf8(path.to_vec()).expect("non-UTF8 path")).collect::<BTreeSet<_>>();
    let reviewed = review_pull_request(repo, &format!("{repo} PR #{number}"), &root, number, &base, &head, &[], &[])
        .expect("service review failed");
    assert_eq!(reviewed.merge_base.as_deref(), Some(merge_base.as_str()));
    let actual_paths = reviewed.files.iter().map(|file| file.path.clone()).collect::<BTreeSet<_>>();
    assert_eq!(actual_paths, expected_paths, "service inventory differs from git diff merge-base..head");
    assert!(!reviewed.files.is_empty(), "PR has no changed files");

    let sample = reviewed.files.iter().find(|file| file.diff.as_deref().is_some_and(|diff| diff.contains("@@ ")))
        .expect("PR has no textual changed file");
    let literal = format!(":(literal){}", sample.path);
    let expected_patch = String::from_utf8(run("git", &["--no-lazy-fetch", "-C", root_text, "--no-pager", "diff", "--no-ext-diff", "--no-textconv", "--no-renames", "--no-color", "--unified=3", &merge_base, &head, "--", &literal], &root)).expect("invalid patch");
    assert_eq!(sample.diff.as_deref(), Some(expected_patch.as_str()), "service diff differs from git diff");
    assert!(expected_patch.lines().any(|line| line.starts_with("@@ ")));

    // Independently prove the sample's immutable head blob exists and is text;
    // do not compare it with the mutable current checkout file.
    let head_blob = run("git", &["--no-lazy-fetch", "-C", root_text, "show", &format!("{head}:{}", sample.path)], &root);
    assert!(!head_blob.contains(&0), "sample head blob is binary");
}
