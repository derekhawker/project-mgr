use crate::management::{ManagementStore, VerificationStatus};
use serde::Serialize;
use std::collections::BTreeMap;
use std::fs;
use std::io::{Read, Write};
use std::path::{Path, PathBuf};
use std::process::{Command, Stdio};

#[cfg(test)]
thread_local! {
    static GIT_INVOCATIONS: std::cell::Cell<usize> = const { std::cell::Cell::new(0) };
}

#[derive(Clone, Debug, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct ReviewFile {
    pub path: String,
    pub layers: Vec<ReviewLayer>,
    pub status: String,
    pub change_source: String,
    pub diff: Option<String>,
    pub diff_error: Option<String>,
    pub viewed: bool,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq, Serialize, serde::Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum ReviewLayer {
    Lockfiles,
    #[serde(alias = "generatedMechanical")]
    Generated,
    DataFixtures,
    #[serde(alias = "tooling")]
    ConfigCi,
    AgentAssets,
    SourceCode,
    Tests,
    Dependencies,
    Docs,
    OtherChanges,
}

pub const ALL_REVIEW_LAYERS: [ReviewLayer; 10] = [
    ReviewLayer::Lockfiles,
    ReviewLayer::Generated,
    ReviewLayer::AgentAssets,
    ReviewLayer::DataFixtures,
    ReviewLayer::Tests,
    ReviewLayer::Docs,
    ReviewLayer::ConfigCi,
    ReviewLayer::Dependencies,
    ReviewLayer::SourceCode,
    ReviewLayer::OtherChanges,
];

fn is_source_extension(extension: Option<&str>) -> bool {
    matches!(
        extension,
        Some(
            "rs" | "go"
                | "js"
                | "jsx"
                | "mjs"
                | "cjs"
                | "ts"
                | "tsx"
                | "mts"
                | "cts"
                | "css"
                | "scss"
                | "sass"
                | "less"
                | "html"
                | "htm"
                | "vue"
                | "svelte"
                | "astro"
                | "py"
                | "pyi"
                | "java"
                | "kt"
                | "kts"
                | "swift"
                | "c"
                | "h"
                | "cc"
                | "hh"
                | "cpp"
                | "hpp"
                | "cxx"
                | "hxx"
                | "cs"
                | "fs"
                | "fsx"
                | "php"
                | "rb"
                | "r"
                | "scala"
                | "sc"
                | "clj"
                | "cljs"
                | "cljc"
                | "ex"
                | "exs"
                | "erl"
                | "hrl"
                | "hs"
                | "lhs"
                | "lua"
                | "sql"
                | "pl"
                | "pm"
        )
    )
}

fn is_agent_asset_path(components: &[&str], basename: &str) -> bool {
    if matches!(basename, "agents.md" | "claude.md")
        || components.windows(2).any(|pair| {
            matches!(
                pair,
                [".agents", "skills" | "rules"] | [".claude", "agents" | "skills" | "commands"]
            )
        })
        || components.windows(2).any(|pair| {
            pair[0] == ".claude-plugin" && matches!(pair[1], "plugin.json" | "marketplace.json")
        })
        || components.windows(2).any(|pair| {
            pair[0] == ".opencode"
                && matches!(
                    pair[1],
                    "agents" | "skills" | "commands" | "plugins" | "references" | "comm"
                )
        })
        || (components.first() == Some(&"opencode")
            && components.get(1).is_some_and(|part| {
                matches!(*part, "agents" | "skills" | "references" | "plugins")
            }))
        || components.windows(3).any(|parts| {
            parts[0] == "plugins"
                && parts[1] == ".opencode"
                && matches!(
                    parts[2],
                    "agents" | "skills" | "commands" | "plugins" | "references" | "comm"
                )
        })
    {
        return true;
    }
    false
}

fn classify_layers(path: &str, _diff: Option<&str>) -> Vec<ReviewLayer> {
    let normalized = path.replace('\\', "/");
    let lower = normalized.to_ascii_lowercase();
    let basename = lower.rsplit('/').next().unwrap_or(&lower);
    let components = lower.split('/').collect::<Vec<_>>();
    let extension = basename.rsplit_once('.').map(|(_, ext)| ext);
    let category = if matches!(
        basename,
        "package-lock.json"
            | "npm-shrinkwrap.json"
            | "pnpm-lock.yaml"
            | "yarn.lock"
            | "cargo.lock"
            | "go.sum"
            | "poetry.lock"
            | "pipfile.lock"
            | "composer.lock"
            | "gemfile.lock"
            | "mix.lock"
            | "bun.lock"
            | "bun.lockb"
            | "deno.lock"
            | "gradle.lockfile"
            | "packages.lock.json"
    ) {
        ReviewLayer::Lockfiles
    } else if components.contains(&"generated")
        || basename.contains(".generated.")
        || basename.ends_with("_generated.rs")
        || basename.ends_with("_generated.go")
        || basename.ends_with(".pb.go")
        || basename.ends_with(".gen.rs")
        || basename.ends_with(".gen.go")
    {
        ReviewLayer::Generated
    } else if is_agent_asset_path(&components, basename) {
        ReviewLayer::AgentAssets
    } else if components
        .iter()
        .any(|part| matches!(*part, "data" | "fixture" | "fixtures" | "testdata"))
    {
        ReviewLayer::DataFixtures
    } else {
        let in_test_directory = components
            .iter()
            .any(|part| matches!(*part, "test" | "tests" | "__tests__"));
        let test_name = [".test.", ".spec."]
            .iter()
            .any(|marker| basename.contains(marker))
            || basename.starts_with(".stories.")
            || basename.contains(".stories.");
        if in_test_directory || test_name || basename.ends_with("_test.go") {
            ReviewLayer::Tests
        } else if matches!(
            basename.rsplit('.').next(),
            Some("md" | "mdx" | "rst" | "adoc")
        ) || components
            .iter()
            .any(|part| matches!(*part, "docs" | "doc"))
        {
            ReviewLayer::Docs
        } else if basename == "agents.md"
            || components.iter().any(|part| {
                matches!(
                    *part,
                    ".github" | ".buildkite" | ".circleci" | ".husky" | ".vscode" | ".devcontainer"
                )
            })
            || components.contains(&"capabilities")
            || (components
                .iter()
                .any(|part| matches!(*part, "scripts" | "tools"))
                && !is_source_extension(extension))
            || matches!(
                basename,
                "makefile"
                    | "gnumakefile"
                    | "justfile"
                    | "dockerfile"
                    | "rustfmt.toml"
                    | "clippy.toml"
                    | ".editorconfig"
                    | ".gitignore"
                    | ".gitattributes"
                    | ".dockerignore"
                    | ".npmrc"
                    | ".nvmrc"
                    | "tauri.conf.json"
                    | ".gitlab-ci.yml"
                    | ".pre-commit-config.yaml"
            )
            || basename.starts_with("tsconfig")
            || basename.starts_with("jsconfig")
            || basename.starts_with("eslint.config.")
        {
            ReviewLayer::ConfigCi
        } else if matches!(
            basename,
            "package.json"
                | "cargo.toml"
                | "go.mod"
                | "pyproject.toml"
                | "requirements.txt"
                | "gemfile"
                | "composer.json"
        ) {
            ReviewLayer::Dependencies
        } else if matches!(extension, Some("json")) {
            ReviewLayer::DataFixtures
        } else if is_source_extension(extension) {
            ReviewLayer::SourceCode
        } else {
            ReviewLayer::OtherChanges
        }
    };
    vec![category]
}

fn claude_plugin_component_root(path: &str) -> Option<String> {
    let normalized = path.replace('\\', "/");
    let components = normalized.split('/').collect::<Vec<_>>();
    if components.first() == Some(&"plugins")
        && components.len() >= 4
        && matches!(components[2], "agents" | "skills" | "commands")
    {
        return Some(format!(
            "plugins/{}/.claude-plugin/plugin.json",
            components[1]
        ));
    }
    if components.len() >= 2 && matches!(components[0], "agents" | "skills" | "commands") {
        return Some(".claude-plugin/plugin.json".into());
    }
    None
}

fn is_explicit_data_fixture_path(path: &str) -> bool {
    path.replace('\\', "/")
        .to_ascii_lowercase()
        .split('/')
        .any(|part| matches!(part, "data" | "fixture" | "fixtures" | "testdata"))
}

fn is_generic_json_fallback(path: &str) -> bool {
    path.replace('\\', "/")
        .rsplit('/')
        .next()
        .and_then(|basename| basename.rsplit_once('.').map(|(_, extension)| extension))
        .is_some_and(|extension| extension.eq_ignore_ascii_case("json"))
        && !is_explicit_data_fixture_path(path)
}

pub(crate) fn retain_existing_inventory_paths(
    root: &Path,
    paths: &mut std::collections::HashSet<String>,
) {
    paths.retain(|relative| fs::symlink_metadata(root.join(relative)).is_ok());
}

pub(crate) fn is_claude_plugin_component_path(path: &str) -> bool {
    claude_plugin_component_root(path).is_some()
}

fn classify_layers_with_inventory(
    path: &str,
    diff: Option<&str>,
    inventory_paths: &std::collections::HashSet<String>,
) -> Vec<ReviewLayer> {
    if claude_plugin_component_root(path)
        .is_some_and(|manifest| inventory_paths.contains(&manifest))
    {
        let baseline = classify_layers(path, diff)[0];
        if matches!(baseline, ReviewLayer::Lockfiles | ReviewLayer::Generated) {
            vec![baseline]
        } else {
            vec![ReviewLayer::AgentAssets]
        }
    } else {
        classify_layers(path, diff)
    }
}

fn classify_layers_with_rules(
    path: &str,
    diff: Option<&str>,
    rules: &[crate::change_review_rules::CompiledWorkspaceRule],
    generated: bool,
    repository_id: &str,
    overrides: &[crate::change_review_rules::PathCategoryOverride],
    inventory_paths: &std::collections::HashSet<String>,
) -> Vec<ReviewLayer> {
    if let Some(category) =
        crate::change_review_rules::category_override_for_path(repository_id, path, overrides)
    {
        return vec![category];
    }
    let baseline = classify_layers_with_inventory(path, diff, inventory_paths)[0];
    if generated && baseline != ReviewLayer::Lockfiles {
        return vec![ReviewLayer::Generated];
    }
    if baseline == ReviewLayer::DataFixtures && is_generic_json_fallback(path) {
        let normalized = path.replace('\\', "/");
        return vec![rules
            .iter()
            .find(|rule| rule.matcher.matches(&normalized, generated))
            .map(|rule| rule.category)
            .unwrap_or(baseline)];
    }
    if !matches!(
        baseline,
        ReviewLayer::SourceCode | ReviewLayer::OtherChanges
    ) {
        return vec![baseline];
    }
    let normalized = path.replace('\\', "/");
    vec![rules
        .iter()
        .find(|rule| rule.matcher.matches(&normalized, generated))
        .map(|rule| rule.category)
        .unwrap_or(baseline)]
}

pub(crate) fn classify_workspace_path_with_generated(
    path: &str,
    rules: &[crate::change_review_rules::CompiledWorkspaceRule],
    generated: bool,
) -> ReviewLayer {
    classify_layers_with_rules(path, None, rules, generated, "", &[], &Default::default())[0]
}

pub(crate) fn classify_workspace_path_with_inventory(
    path: &str,
    rules: &[crate::change_review_rules::CompiledWorkspaceRule],
    generated: bool,
    inventory_paths: &[String],
) -> ReviewLayer {
    let paths = inventory_paths.iter().cloned().collect();
    classify_workspace_path_with_inventory_set(path, rules, generated, &paths)
}

/// Classify using an inventory set shared across paths in the same repository.
pub(crate) fn classify_workspace_path_with_inventory_set(
    path: &str,
    rules: &[crate::change_review_rules::CompiledWorkspaceRule],
    generated: bool,
    inventory_paths: &std::collections::HashSet<String>,
) -> ReviewLayer {
    classify_layers_with_rules(path, None, rules, generated, "", &[], inventory_paths)[0]
}

pub(crate) fn generated_attribute_paths(
    path: &Path,
    files: impl Iterator<Item = String>,
) -> Result<std::collections::HashSet<String>, String> {
    generated_attribute_paths_at(path, "HEAD", files, false)
}

fn generated_attribute_paths_at(
    path: &Path,
    revision: &str,
    files: impl Iterator<Item = String>,
    no_replace_objects: bool,
) -> Result<std::collections::HashSet<String>, String> {
    let files = files.collect::<Vec<_>>();
    if files.is_empty() {
        return Ok(std::collections::HashSet::new());
    }
    let mut command = Command::new("git");
    if no_replace_objects {
        command
            .env("GIT_NO_REPLACE_OBJECTS", "1")
            .arg("--no-lazy-fetch");
    }
    let mut child = match command
        .arg("-C")
        .arg(path)
        .args([
            "check-attr",
            "--source",
            revision,
            "-z",
            "linguist-generated",
            "--stdin",
        ])
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(Stdio::null())
        .spawn()
    {
        Ok(child) => child,
        Err(_) => return Err("Could not inspect generated attributes at the analyzed ref.".into()),
    };
    let Some(mut stdin) = child.stdin.take() else {
        let _ = child.kill();
        let _ = child.wait();
        return Err(
            "Could not provide repository paths for generated-attribute inspection.".into(),
        );
    };
    let Some(mut stdout) = child.stdout.take() else {
        let _ = child.kill();
        let _ = child.wait();
        return Err("Could not read generated-attribute inspection results.".into());
    };
    // Drain stdout while writing: either pipe can fill before Git has read all paths.
    let reader = match std::thread::Builder::new().spawn(move || {
        let mut output = Vec::new();
        stdout.read_to_end(&mut output).map(|_| output)
    }) {
        Ok(reader) => reader,
        Err(_) => {
            let _ = child.kill();
            let _ = child.wait();
            return Err("Could not read generated-attribute inspection results.".into());
        }
    };
    let write_result = files.iter().try_for_each(|file| {
        stdin.write_all(file.as_bytes())?;
        stdin.write_all(&[0])
    });
    drop(stdin);
    finish_attribute_inspection(child, reader, write_result, no_replace_objects)
}

fn finish_attribute_inspection(
    mut child: std::process::Child,
    reader: std::thread::JoinHandle<std::io::Result<Vec<u8>>>,
    write_result: std::io::Result<()>,
    no_replace_objects: bool,
) -> Result<std::collections::HashSet<String>, String> {
    if write_result.is_err() {
        let _ = child.kill();
    }
    let status = child.wait();
    if status.is_err() {
        let _ = child.kill();
        let _ = child.wait();
    }
    let output = reader.join();
    if write_result.is_err() {
        if no_replace_objects {
            return Err(PR_INSPECTION_ERROR.into());
        }
        return Err(
            "Could not provide repository paths for generated-attribute inspection.".into(),
        );
    }
    let output = output
        .map_err(|_| "Could not read generated-attribute inspection results.")?
        .map_err(|_| "Could not read generated-attribute inspection results.")?;
    if !status.is_ok_and(|status| status.success()) {
        if no_replace_objects {
            return Err(PR_INSPECTION_ERROR.into());
        }
        return Err("Could not inspect generated attributes at the analyzed ref.".into());
    }
    Ok(output
        .split(|byte| *byte == 0)
        .collect::<Vec<_>>()
        .chunks_exact(3)
        .filter_map(|entry| {
            (entry[1] == b"linguist-generated" && entry[2] == b"set")
                .then(|| String::from_utf8_lossy(entry[0]).into_owned())
        })
        .collect())
}

fn is_binary_patch(text: &str) -> bool {
    text.lines()
        .take_while(|line| !line.starts_with("@@ "))
        .any(|line| line.starts_with("Binary files ") || line == "GIT binary patch")
}

#[derive(Clone, Debug, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct ReviewViewState {
    pub head_commit: String,
    pub viewed_files: Vec<String>,
}

#[derive(Clone, Debug, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct ReviewRepository {
    pub repository_id: String,
    pub name: String,
    pub path: String,
    pub comparison_target: Option<String>,
    pub merge_base: Option<String>,
    pub comparison_error: Option<String>,
    pub files: Vec<ReviewFile>,
    pub path_overrides: Vec<crate::change_review_rules::PathCategoryOverride>,
}

fn git(path: &Path, args: &[&str]) -> Result<Vec<u8>, String> {
    #[cfg(test)]
    GIT_INVOCATIONS.with(|count| count.set(count.get() + 1));
    let output = Command::new("git")
        .arg("-C")
        .arg(path)
        .args(args)
        .output()
        .map_err(|error| format!("could not run Git: {error}"))?;
    if !output.status.success() {
        return Err(String::from_utf8_lossy(&output.stderr).trim().to_owned());
    }
    Ok(output.stdout)
}

const PR_INSPECTION_ERROR: &str = "Could not inspect pull request objects. Ensure the repository has complete objects (fetch missing objects in the partial clone) and Git supports --no-lazy-fetch, then try again.";

// Fail closed on Git versions without --no-lazy-fetch: inspection must never
// start an unbounded network fetch for a missing partial-clone object.
// Bound memory before waiting for Git, killing it when the cap is exceeded.
pub(crate) fn pr_git_bounded(path: &Path, args: &[&str], limit: usize) -> Result<Vec<u8>, String> {
    use std::time::{Duration, Instant};
    let mut command = Command::new("git");
    command
        .env("GIT_NO_REPLACE_OBJECTS", "1")
        .env("GIT_TERMINAL_PROMPT", "0")
        .env("GIT_NO_LAZY_FETCH", "1")
        .arg("--no-lazy-fetch")
        .arg("-C")
        .arg(path)
        .args(args)
        .stdout(Stdio::piped())
        .stderr(Stdio::null());
    #[cfg(target_os = "linux")]
    {
        use std::os::unix::process::CommandExt;
        command.process_group(0);
    }
    let mut child = command.spawn().map_err(|_| "Could not run Git.")?;
    let stdout = child.stdout.take().expect("piped stdout");
    let reader = std::thread::spawn(move || {
        let mut bytes = Vec::new();
        let result = stdout.take(limit as u64 + 1).read_to_end(&mut bytes);
        (result, bytes)
    });
    let deadline = Instant::now() + Duration::from_secs(10);
    let finished = loop {
        #[cfg(target_os = "linux")]
        let state = {
            let mut info: libc::siginfo_t = unsafe { std::mem::zeroed() };
            let rc = unsafe {
                libc::waitid(
                    libc::P_PID,
                    child.id() as libc::id_t,
                    &mut info,
                    libc::WEXITED | libc::WNOHANG | libc::WNOWAIT,
                )
            };
            if rc == -1 {
                Err(())
            } else {
                Ok(unsafe { info.si_pid() } != 0)
            }
        };
        #[cfg(not(target_os = "linux"))]
        let state = child
            .try_wait()
            .map(|status| status.is_some())
            .map_err(|_| ());
        match state {
            Ok(true) => break true,
            Ok(false) if Instant::now() < deadline => std::thread::sleep(Duration::from_millis(10)),
            _ => break false,
        }
    };
    // Kill descendants before reaping the leader: they can retain the pipe and
    // otherwise make the bounded reader join hang forever.
    #[cfg(target_os = "linux")]
    unsafe {
        libc::kill(-(child.id() as libc::pid_t), libc::SIGKILL);
    }
    if !finished {
        let _ = child.kill();
    }
    let waited = child.wait();
    let (read, bytes) = reader.join().map_err(|_| "Could not read Git output.")?;
    if !finished || waited.is_err() {
        return Err("Git verification timed out or failed.".into());
    }
    if read.is_err() {
        return Err("Could not read Git output.".into());
    }
    if bytes.len() > limit {
        return Err("Git output exceeds the review limit.".into());
    }
    if !waited.unwrap().success() {
        return Err(PR_INSPECTION_ERROR.into());
    }
    Ok(bytes)
}

/// Return merge-base contents and the current managed checkout contents for a
/// single PR path. Git object reads and the live file read are independently
/// bounded; no checkout, filters, textconv, or repository scripts are run.
pub(crate) fn pull_request_diff_contents(
    checkout: &Path,
    base: &str,
    head: &str,
    file: &str,
) -> Result<(String, String), String> {
    const LIMIT: usize = 1024 * 1024;
    if file.is_empty()
        || file.len() > 4096
        || file.contains('\0')
        || !Path::new(file)
            .components()
            .all(|part| matches!(part, std::path::Component::Normal(_)))
        || ![base, head]
            .iter()
            .all(|id| matches!(id.len(), 40 | 64) && id.bytes().all(|b| b.is_ascii_hexdigit()))
    {
        return Err("Invalid pull request diff identity or path.".into());
    }
    let head_at_checkout = pr_git_bounded(checkout, &["rev-parse", "HEAD"], 128)?;
    if String::from_utf8(head_at_checkout)
        .map_err(|_| "Invalid checkout head.")?
        .trim()
        != head
    {
        return Err("Pull request checkout is stale; provision the current head first.".into());
    }
    let merge_base = pr_git_bounded(checkout, &["merge-base", base, head], 128)?;
    let merge_base = String::from_utf8(merge_base).map_err(|_| "Invalid merge base.")?;
    let merge_base = merge_base.trim();
    if merge_base.is_empty() {
        return Err("Could not find a pull request merge base.".into());
    }

    let literal = format!(":(literal){file}");
    let tree_entry = pr_git_bounded(
        checkout,
        &["ls-tree", "-z", merge_base, "--", &literal],
        8192,
    )?;
    let old = if tree_entry.is_empty() {
        String::new() // Added relative to merge base.
    } else {
        let mode = tree_entry
            .split(|byte| *byte == 0)
            .next()
            .and_then(|entry| entry.split(|byte| *byte == b' ').next())
            .unwrap_or_default();
        if mode == b"120000" {
            return Err("Symbolic links are not available as text contents.".into());
        }
        if !matches!(mode, b"100644" | b"100755") {
            return Err("Pull request path is not a regular file.".into());
        }
        let spec = format!("{merge_base}:{file}");
        let bytes = pr_git_bounded(checkout, &["cat-file", "blob", &spec], LIMIT)?;
        decode_pr_text(bytes)?
    };

    let dir = cap_std::fs::Dir::open_ambient_dir(checkout, cap_std::ambient_authority())
        .map_err(|_| "Could not open pull request checkout.")?;
    let mut options = cap_std::fs::OpenOptions::new();
    options.read(true);
    #[cfg(unix)]
    {
        use cap_std::fs::OpenOptionsExt;
        options.custom_flags(libc::O_NONBLOCK | libc::O_NOFOLLOW);
    }
    let live = match dir.open_with(Path::new(file), &options) {
        Ok(file) => {
            let metadata = file
                .metadata()
                .map_err(|_| "Could not inspect pull request file.")?;
            if !metadata.is_file() || metadata.len() > LIMIT as u64 {
                return Err("Pull request file is not a bounded regular file.".into());
            }
            let mut bytes = Vec::new();
            file.take(LIMIT as u64 + 1)
                .read_to_end(&mut bytes)
                .map_err(|_| "Could not read pull request file.")?;
            if bytes.len() > LIMIT {
                return Err("Pull request file exceeds the 1 MiB limit.".into());
            }
            decode_pr_text(bytes)?
        }
        Err(error) if error.kind() == std::io::ErrorKind::NotFound => String::new(), // Deleted.
        Err(_) => return Err("Could not safely read pull request file.".into()),
    };
    let final_head = pr_git_bounded(checkout, &["rev-parse", "HEAD"], 128)?;
    if String::from_utf8(final_head)
        .map_err(|_| "Invalid checkout head.")?
        .trim()
        != head
    {
        return Err("Pull request checkout changed while loading this file.".into());
    }
    Ok((old, live))
}

fn decode_pr_text(bytes: Vec<u8>) -> Result<String, String> {
    if bytes.contains(&0) {
        return Err("Binary file; text contents unavailable.".into());
    }
    String::from_utf8(bytes).map_err(|_| "Pull request file is not UTF-8 text.".into())
}

// Fetch may invoke network transports and credential helpers. Keep the leader
// unreaped until its process group has been killed, even on successful exit.
pub(crate) fn pr_fetch_with_timeout(
    command: &mut Command,
    timeout: std::time::Duration,
) -> Result<(), String> {
    #[cfg(target_os = "linux")]
    {
        use std::os::unix::process::CommandExt;
        command.process_group(0);
    }
    let mut child = command
        .stdin(Stdio::null())
        .stdout(Stdio::null())
        .stderr(Stdio::null())
        .spawn()
        .map_err(|_| "Could not fetch pull request commits.")?;
    let deadline = std::time::Instant::now() + timeout;
    let result = loop {
        #[cfg(target_os = "linux")]
        let finished = {
            let mut info: libc::siginfo_t = unsafe { std::mem::zeroed() };
            let rc = unsafe {
                libc::waitid(
                    libc::P_PID,
                    child.id(),
                    &mut info,
                    libc::WEXITED | libc::WNOHANG | libc::WNOWAIT,
                )
            };
            if rc == -1 {
                Err(())
            } else {
                Ok(unsafe { info.si_pid() } != 0)
            }
        };
        #[cfg(not(target_os = "linux"))]
        let finished = child
            .try_wait()
            .map(|status| status.is_some())
            .map_err(|_| ());
        match finished {
            Ok(true) => break Ok(()),
            Ok(false) if std::time::Instant::now() < deadline => {
                std::thread::sleep(std::time::Duration::from_millis(20))
            }
            Ok(false) => {
                break Err(
                    "Pull request fetch timed out. Check network connectivity and try again.",
                )
            }
            Err(()) => break Err("Could not wait for pull request fetch."),
        }
    };
    #[cfg(target_os = "linux")]
    unsafe {
        libc::kill(-(child.id() as libc::pid_t), libc::SIGKILL);
    }
    if result.is_err() {
        let _ = child.kill();
    }
    let status = child
        .wait()
        .map_err(|_| "Could not wait for pull request fetch.")?;
    result?;
    if !status.success() {
        return Err("Could not fetch pull request commits.".into());
    }
    Ok(())
}

/// Fetch the PR ref without writing local refs or FETCH_HEAD, then verify the
/// immutable GitHub head. The caller must verify the repository's origin first.
pub(crate) fn ensure_pull_request_head(path: &Path, number: u64, head: &str) -> Result<(), String> {
    if number == 0
        || !matches!(head.len(), 40 | 64)
        || !head.bytes().all(|byte| byte.is_ascii_hexdigit())
    {
        return Err("Invalid pull request number or commit ID.".into());
    }
    ensure_pr_commit(path, head, &format!("refs/pull/{number}/head"))
}

fn ensure_pr_commit(root: &Path, id: &str, source: &str) -> Result<(), String> {
    let has_commit =
        || pr_git_bounded(root, &["cat-file", "-e", &format!("{id}^{{commit}}")], 128).is_ok();
    if !has_commit() {
        let mut command = Command::new("git");
        command
            .env("GIT_NO_REPLACE_OBJECTS", "1")
            .env("GIT_TERMINAL_PROMPT", "0")
            .arg("-C")
            .arg(root)
            .args([
                "-c",
                "fetch.writeCommitGraph=false",
                "fetch",
                "--no-tags",
                "--no-recurse-submodules",
                "--no-write-fetch-head",
                "--no-auto-maintenance",
                "--refmap=",
                "origin",
                source,
            ]);
        pr_fetch_with_timeout(&mut command, std::time::Duration::from_secs(30))?;
        if !has_commit() {
            return Err(format!("Could not fetch the exact pull request commits from origin; the pull request may have changed or the remote may be unavailable. {PR_INSPECTION_ERROR}"));
        }
    }
    Ok(())
}

fn classify_status(raw: &str) -> String {
    let status = raw.trim();
    if status == "??" {
        "untracked".into()
    } else if matches!(status, "UU" | "AA" | "DD" | "AU" | "UA" | "DU" | "UD") {
        "conflicted".into()
    } else if status.is_empty() {
        "changed".into()
    } else {
        status.to_owned()
    }
}

fn diff_for(
    path: &Path,
    file: &str,
    status: &str,
    old_ref: Option<&str>,
    new_ref: Option<&str>,
) -> (Option<String>, Option<String>) {
    if status == "untracked" {
        let relative_path = Path::new(file);
        if file.is_empty()
            || !relative_path
                .components()
                .all(|part| matches!(part, std::path::Component::Normal(_)))
        {
            return (None, Some("Invalid repository-relative file path.".into()));
        }
        let mut ancestor = path.to_path_buf();
        for part in relative_path.components() {
            ancestor.push(part);
            if fs::symlink_metadata(&ancestor)
                .map(|metadata| metadata.file_type().is_symlink())
                .unwrap_or(false)
            {
                return (
                    None,
                    Some("Symbolic links are not included as text diffs.".into()),
                );
            }
        }
        let file_path = path.join(file);
        match fs::read(&file_path) {
            Ok(bytes) if bytes.len() > 1024 * 1024 => (
                None,
                Some("File is larger than 1 MiB; text diff unavailable.".into()),
            ),
            Ok(bytes) if bytes.contains(&0) => {
                (None, Some("Binary file; text diff unavailable.".into()))
            }
            Ok(bytes) => match String::from_utf8(bytes) {
                Ok(text) => {
                    let diff = text
                        .lines()
                        .map(|line| format!("+{line}\n"))
                        .collect::<String>();
                    (
                        Some(format!(
                            "--- /dev/null\n+++ b/{file}\n@@ -0,0 +1,{} @@\n{diff}",
                            text.lines().count()
                        )),
                        None,
                    )
                }
                Err(_) => (
                    None,
                    Some("File is not UTF-8 text; text diff unavailable.".into()),
                ),
            },
            Err(error) => (None, Some(format!("Could not read file: {error}"))),
        }
    } else if old_ref.is_some() {
        let mut args = vec![
            "--no-pager",
            "diff",
            "--no-ext-diff",
            "--no-renames",
            "--no-color",
            "--unified=3",
        ];
        args.push(old_ref.unwrap());
        if let Some(new_ref) = new_ref {
            args.push(new_ref);
        }
        let literal = format!(":(literal){file}");
        args.extend(["--", &literal]);
        let target_label = new_ref.unwrap_or("working tree");
        match git(path, &args) {
            Ok(bytes) => match String::from_utf8(bytes) {
                Ok(text) if is_binary_patch(&text) => {
                    (None, Some("Binary file; text diff unavailable.".into()))
                }
                Ok(text) if text.is_empty() && status == "conflicted" => (
                    None,
                    Some(format!("Conflict has no text diff against {target_label}.")),
                ),
                Ok(text) => (Some(text), None),
                Err(_) => (
                    None,
                    Some("Binary or non-text file; text diff unavailable.".into()),
                ),
            },
            Err(error) => (None, Some(error)),
        }
    } else {
        (
            None,
            Some("Diff unavailable because the comparison base could not be resolved.".into()),
        )
    }
}

/// Read an untracked file through a directory capability, without following
/// symlinks or blocking on special files. Both the input and rendered patch are
/// bounded because adding line prefixes can make the latter slightly larger.
fn untracked_diff_for(root: &Path, file: &str, limit: usize) -> (Option<String>, Option<String>) {
    const FILE_LIMIT: usize = 1024 * 1024;
    let relative = Path::new(file);
    if file.is_empty()
        || !relative
            .components()
            .all(|part| matches!(part, std::path::Component::Normal(_)))
    {
        return (None, Some("Invalid repository-relative file path.".into()));
    }
    let dir = match cap_std::fs::Dir::open_ambient_dir(root, cap_std::ambient_authority()) {
        Ok(dir) => dir,
        Err(_) => return (None, Some("Could not open repository directory safely.".into())),
    };
    let mut options = cap_std::fs::OpenOptions::new();
    options.read(true);
    #[cfg(unix)]
    {
        use cap_std::fs::OpenOptionsExt;
        options.custom_flags(libc::O_NOFOLLOW | libc::O_NONBLOCK);
    }
    let input = match dir.open_with(relative, &options) {
        Ok(input) => input,
        Err(error) if error.kind() == std::io::ErrorKind::NotFound => {
            return (None, Some("Untracked file is unavailable.".into()));
        }
        Err(_) => return (None, Some("Symbolic links or special files are not included as text diffs.".into())),
    };
    let metadata = match input.metadata() {
        Ok(metadata) => metadata,
        Err(_) => return (None, Some("Could not inspect untracked file safely.".into())),
    };
    if !metadata.is_file() {
        return (None, Some("Symbolic links or special files are not included as text diffs.".into()));
    }
    if metadata.len() > FILE_LIMIT as u64 {
        return (None, Some("File is larger than 1 MiB; text diff unavailable.".into()));
    }
    let mut bytes = Vec::new();
    if input.take(FILE_LIMIT as u64 + 1).read_to_end(&mut bytes).is_err() {
        return (None, Some("Could not read untracked file safely.".into()));
    }
    if bytes.len() > FILE_LIMIT {
        return (None, Some("File is larger than 1 MiB; text diff unavailable.".into()));
    }
    if bytes.contains(&0) {
        return (None, Some("Binary file; text diff unavailable.".into()));
    }
    let text = match String::from_utf8(bytes) {
        Ok(text) => text,
        Err(_) => return (None, Some("File is not UTF-8 text; text diff unavailable.".into())),
    };
    let patch = format!("--- /dev/null\n+++ b/{file}\n@@ -0,0 +1,{} @@\n{}", text.lines().count(), text.lines().map(|line| format!("+{line}\n")).collect::<String>());
    if patch.len() > limit {
        return (None, Some("Pull request patch budget exceeded.".into()));
    }
    (Some(patch), None)
}

/// Review immutable PR commits in a verified checkout. `origin` must be the
/// GitHub base repository selected by the caller, not the fork. Missing objects
/// are fetched without updating refs or FETCH_HEAD; no checkout is performed.
/// The caller must obtain both full object IDs and the PR number from GitHub.
pub(crate) fn review_pull_request(
    repository_id: &str,
    name: &str,
    path: &Path,
    number: u64,
    base: &str,
    head: &str,
    rules: &[crate::change_review_rules::CompiledWorkspaceRule],
    overrides: &[crate::change_review_rules::PathCategoryOverride],
) -> Result<ReviewRepository, String> {
    review_pull_request_with_source(
        repository_id,
        name,
        path,
        number,
        base,
        head,
        rules,
        overrides,
        false,
    )
}

/// Review a pull request against the live working tree of a checkout that the
/// caller has verified corresponds to this PR. This intentionally includes
/// tracked edits and untracked files; callers are responsible for checkout
/// identity verification.
pub(crate) fn review_pull_request_live(
    repository_id: &str,
    name: &str,
    path: &Path,
    number: u64,
    base: &str,
    head: &str,
    rules: &[crate::change_review_rules::CompiledWorkspaceRule],
    overrides: &[crate::change_review_rules::PathCategoryOverride],
) -> Result<ReviewRepository, String> {
    review_pull_request_with_source(
        repository_id,
        name,
        path,
        number,
        base,
        head,
        rules,
        overrides,
        true,
    )
}

fn review_pull_request_with_source(
    repository_id: &str,
    name: &str,
    path: &Path,
    number: u64,
    base: &str,
    head: &str,
    rules: &[crate::change_review_rules::CompiledWorkspaceRule],
    overrides: &[crate::change_review_rules::PathCategoryOverride],
    include_live_changes: bool,
) -> Result<ReviewRepository, String> {
    const LIST_LIMIT: usize = 8 * 1024 * 1024;
    const PATCH_LIMIT: usize = 1024 * 1024;
    const TOTAL_PATCH_LIMIT: usize = 8 * 1024 * 1024;
    const PATCH_COUNT_LIMIT: usize = 1000;
    if number == 0
        || ![base, head].iter().all(|id| {
            matches!(id.len(), 40 | 64) && id.bytes().all(|byte| byte.is_ascii_hexdigit())
        })
    {
        return Err("Invalid pull request number or commit ID.".into());
    }
    let root = validate_repo_root(path)?;
    let shallow =
        pr_git_bounded(&root, &["rev-parse", "--is-shallow-repository"], 16).map_err(|error| {
            format!("Could not determine whether the repository is shallow. {error}")
        })?;
    if shallow != b"false\n" {
        return Err("Pull request review is unavailable in a shallow repository; complete its history first.".into());
    }
    for (id, source) in [
        (head, format!("refs/pull/{number}/head")),
        (base, base.to_owned()),
    ] {
        ensure_pr_commit(&root, id, &source)?;
    }
    let merge_base = pr_git_bounded(&root, &["merge-base", base, head], 128).map_err(|error| {
        format!("Could not find a merge base for the pull request commits. {error}")
    })?;
    let merge_base = String::from_utf8(merge_base)
        .map_err(|_| "Invalid merge base.")?
        .trim()
        .to_owned();
    if merge_base.is_empty() {
        return Err("Could not find a merge base for the pull request commits.".into());
    }
    let mut name_args = vec![
        "diff",
        "--name-only",
        "-z",
        "--no-renames",
        "--no-ext-diff",
        "--no-textconv",
        &merge_base,
    ];
    if !include_live_changes {
        name_args.push(head);
    }
    name_args.push("--");
    let names = pr_git_bounded(&root, &name_args, LIST_LIMIT)
        .map_err(|error| format!("Could not list pull request changes. {error}"))?;
    let mut files = names
        .split(|byte| *byte == 0)
        .filter(|entry| !entry.is_empty())
        .map(|entry| String::from_utf8_lossy(entry).into_owned())
        .collect::<Vec<_>>();
    // Only the explicit live mode observes workspace status or file contents.
    let mut untracked = std::collections::HashSet::new();
    if include_live_changes {
        let live_status = pr_git_bounded(
            &root,
            &["status", "--porcelain=v1", "-z", "--untracked-files=all"],
            LIST_LIMIT,
        )?;
        for entry in live_status
            .split(|byte| *byte == 0)
            .filter(|entry| entry.len() >= 4)
        {
            if &entry[..2] == b"??" {
                let file = String::from_utf8_lossy(&entry[3..]).into_owned();
                untracked.insert(file.clone());
                files.push(file);
            }
        }
    }
    files.sort();
    files.dedup();
    let (inventory, inventory_warning) = match pr_git_bounded(
        &root,
        &["ls-tree", "-r", "--name-only", "-z", head],
        LIST_LIMIT,
    ) {
        Ok(inventory) => (
            inventory
                .split(|byte| *byte == 0)
                .filter(|entry| !entry.is_empty())
                .map(|entry| String::from_utf8_lossy(entry).into_owned())
                .collect(),
            None,
        ),
        Err(error) => (
            Default::default(),
            Some(format!(
                "Tree inventory unavailable; plugin classification may be incomplete. {error}"
            )),
        ),
    };
    let (generated, mut comparison_error) =
        match generated_attribute_paths_at(&root, head, files.iter().cloned(), true) {
            Ok(paths) => (paths, None),
            Err(error) => (
                Default::default(),
                Some(format!(
                    "Generated-file classification unavailable: {error}"
                )),
            ),
        };
    if let Some(warning) = inventory_warning {
        append_comparison_warning(&mut comparison_error, warning);
    }
    let mut total_patch_bytes = 0usize;
    let mut patch_count = 0usize;
    let files = files
        .into_iter()
        .map(|file| {
            let (diff, diff_error) = if patch_count >= PATCH_COUNT_LIMIT
                || total_patch_bytes >= TOTAL_PATCH_LIMIT
            {
                (None, Some("Pull request patch budget exceeded.".into()))
            } else {
                patch_count += 1;
                let literal = format!(":(literal){file}");
                let limit = PATCH_LIMIT.min(TOTAL_PATCH_LIMIT - total_patch_bytes);
                if untracked.contains(&file) {
                    let result = untracked_diff_for(&root, &file, limit);
                    if let Some(diff) = &result.0 {
                        total_patch_bytes += diff.len();
                    }
                    result
                } else {
                    let mut diff_args = vec![
                        "--no-pager",
                        "diff",
                        "--no-ext-diff",
                        "--no-textconv",
                        "--no-renames",
                        "--no-color",
                        "--unified=3",
                        &merge_base,
                    ];
                    if !include_live_changes {
                        diff_args.push(head);
                    }
                    diff_args.extend(["--", &literal]);
                    match pr_git_bounded(&root, &diff_args, limit) {
                        Ok(bytes) => {
                            total_patch_bytes += bytes.len();
                            match String::from_utf8(bytes) {
                                Ok(text) if !is_binary_patch(&text) => (Some(text), None),
                                _ => (
                                    None,
                                    Some("Binary or non-text file; text diff unavailable.".into()),
                                ),
                            }
                        }
                        Err(error) => (None, Some(error)),
                    }
                }
            };
            ReviewFile {
                layers: classify_layers_with_rules(
                    &file,
                    diff.as_deref(),
                    rules,
                    generated.contains(&file),
                    repository_id,
                    overrides,
                    &inventory,
                ),
                path: file,
                status: "changed".into(),
                change_source: "branch".into(),
                diff,
                diff_error,
                viewed: false,
            }
        })
        .collect();
    Ok(ReviewRepository {
        repository_id: repository_id.into(),
        name: name.into(),
        path: root.display().to_string(),
        comparison_target: Some(base.into()),
        merge_base: Some(merge_base),
        comparison_error,
        files,
        path_overrides: overrides
            .iter()
            .filter(|entry| entry.repository_id == repository_id)
            .cloned()
            .collect(),
    })
}

pub fn review_repository(repository_id: &str, name: &str, path: &Path) -> ReviewRepository {
    review_repository_with_rules(repository_id, name, path, &[])
}

fn review_repository_with_rules(
    repository_id: &str,
    name: &str,
    path: &Path,
    rules: &[crate::change_review_rules::CompiledWorkspaceRule],
) -> ReviewRepository {
    review_repository_with_rules_and_overrides(repository_id, name, path, rules, &[])
}

fn review_repository_with_rules_and_overrides(
    repository_id: &str,
    name: &str,
    path: &Path,
    rules: &[crate::change_review_rules::CompiledWorkspaceRule],
    overrides: &[crate::change_review_rules::PathCategoryOverride],
) -> ReviewRepository {
    let canonical = fs::canonicalize(path).unwrap_or_else(|_| path.to_path_buf());
    let mut result = ReviewRepository {
        repository_id: repository_id.to_owned(),
        name: name.to_owned(),
        path: canonical.display().to_string(),
        comparison_target: None,
        merge_base: None,
        comparison_error: None,
        files: Vec::new(),
        path_overrides: overrides
            .iter()
            .filter(|entry| entry.repository_id == repository_id)
            .cloned()
            .collect(),
    };
    if validate_repo_root(path).is_err() {
        result.comparison_error =
            Some("Recorded repository directory is unavailable or is not a Git repository.".into());
        return result;
    }
    let comparison_target = resolve_comparison_target(path);
    let merge_base = match comparison_target {
        Ok((_git_ref, label, merge_base)) => {
            result.comparison_target = Some(label);
            result.merge_base = Some(merge_base.clone());
            Some(merge_base)
        }
        Err(error) => {
            result.comparison_error = Some(error);
            None
        }
    };
    let mut branch_files = BTreeMap::<String, String>::new();
    if let Some(merge_base) = &merge_base {
        if let Ok(names) = git(
            path,
            &[
                "diff",
                "--name-only",
                "-z",
                "--no-renames",
                merge_base,
                "HEAD",
                "--",
            ],
        ) {
            for name in names
                .split(|byte| *byte == 0)
                .filter(|item| !item.is_empty())
            {
                branch_files.insert(String::from_utf8_lossy(name).into_owned(), "changed".into());
            }
        }
    }
    let mut working_files = BTreeMap::<String, String>::new();
    if let Ok(status) = git(
        path,
        &[
            "status",
            "--porcelain=v1",
            "-z",
            "--untracked-files=all",
            "--renames",
        ],
    ) {
        let mut entries = status
            .split(|byte| *byte == 0)
            .filter(|item| item.len() >= 4);
        while let Some(entry) = entries.next() {
            let state = String::from_utf8_lossy(&entry[..2]).trim().to_owned();
            let file = String::from_utf8_lossy(&entry[3..]).into_owned();
            working_files.insert(file, classify_status(&state));
            if state.contains('R') || state.contains('C') {
                // In porcelain -z output, rename/copy entries carry the second
                // path as a separate NUL-delimited record.
                let _ = entries.next();
            }
        }
    }
    let generated_paths = match generated_attribute_paths(
        path,
        branch_files.keys().chain(working_files.keys()).cloned(),
    ) {
        Ok(paths) => paths,
        Err(error) => {
            append_comparison_warning(
                &mut result.comparison_error,
                format!("Generated-file classification unavailable: {error}"),
            );
            std::collections::HashSet::new()
        }
    };
    let tracked_paths = git(path, &["ls-tree", "-r", "--name-only", "-z", "HEAD"])
        .or_else(|_| git(path, &["ls-files", "--cached", "-z"]))
        .unwrap_or_default();
    let mut inventory_paths = tracked_paths
        .split(|byte| *byte == 0)
        .filter(|entry| !entry.is_empty())
        .map(|entry| String::from_utf8_lossy(entry).into_owned())
        .collect::<std::collections::HashSet<_>>();
    inventory_paths.extend(branch_files.keys().cloned());
    inventory_paths.extend(working_files.keys().cloned());
    retain_existing_inventory_paths(path, &mut inventory_paths);
    result.files = branch_files
        .into_iter()
        .map(|(file, status)| {
            let (diff, diff_error) =
                diff_for(path, &file, &status, merge_base.as_deref(), Some("HEAD"));
            ReviewFile {
                layers: classify_layers_with_rules(
                    &file,
                    diff.as_deref(),
                    rules,
                    generated_paths.contains(&file),
                    repository_id,
                    overrides,
                    &inventory_paths,
                ),
                path: file,
                status,
                change_source: "branch".into(),
                diff,
                diff_error,
                viewed: false,
            }
        })
        .chain(working_files.into_iter().map(|(file, status)| {
            let (diff, diff_error) = if status == "conflicted" {
                (
                    None,
                    Some("Conflict has no text diff while unresolved.".into()),
                )
            } else {
                diff_for(path, &file, &status, Some("HEAD"), None)
            };
            ReviewFile {
                layers: classify_layers_with_rules(
                    &file,
                    diff.as_deref(),
                    rules,
                    generated_paths.contains(&file),
                    repository_id,
                    overrides,
                    &inventory_paths,
                ),
                path: file,
                status,
                change_source: "workingTree".into(),
                diff,
                diff_error,
                viewed: false,
            }
        }))
        .collect();
    result
}

pub(crate) fn append_comparison_warning(error: &mut Option<String>, warning: String) {
    *error = Some(match error.take() {
        Some(existing) => format!("{existing} {warning}"),
        None => warning,
    });
}

fn resolve_comparison_target(path: &Path) -> Result<(String, String, String), String> {
    let advertised = git(
        path,
        &[
            "symbolic-ref",
            "--quiet",
            "--short",
            "refs/remotes/origin/HEAD",
        ],
    )
    .ok()
    .and_then(|bytes| String::from_utf8(bytes).ok())
    .map(|target| target.trim().to_owned());
    if let Some(target) =
        advertised.filter(|target| matches!(target.as_str(), "origin/main" | "origin/master"))
    {
        if git(
            path,
            &["rev-parse", "--verify", &format!("{target}^{{commit}}")],
        )
        .is_ok()
        {
            return comparison_with_merge_base(path, target.clone(), target);
        }
    }
    for target in ["origin/main", "origin/master", "main", "master"] {
        if git(
            path,
            &["rev-parse", "--verify", &format!("{target}^{{commit}}")],
        )
        .is_ok()
        {
            let label = if target.starts_with("origin/") {
                target.to_owned()
            } else {
                format!("local {target}")
            };
            return comparison_with_merge_base(path, target.to_owned(), label);
        }
    }
    Err("Cannot resolve origin/main, origin/master, local main, or local master".into())
}

fn comparison_with_merge_base(
    path: &Path,
    git_ref: String,
    label: String,
) -> Result<(String, String, String), String> {
    let merge_base = git(path, &["merge-base", &git_ref, "HEAD"])
        .map_err(|_| format!("Could not find a merge base between {label} and HEAD."))?;
    let merge_base = String::from_utf8_lossy(&merge_base).trim().to_owned();
    if merge_base.is_empty() {
        return Err(format!(
            "Could not find a merge base between {label} and HEAD."
        ));
    }
    Ok((git_ref, label, merge_base))
}

pub fn validate_repo_root(path: &Path) -> Result<PathBuf, String> {
    let canonical = fs::canonicalize(path).map_err(|error| error.to_string())?;
    let root = git(&canonical, &["rev-parse", "--show-toplevel"])?;
    let root = PathBuf::from(String::from_utf8_lossy(&root).trim());
    let root = fs::canonicalize(root).map_err(|error| error.to_string())?;
    if root != canonical {
        return Err("Recorded path is not the repository root.".into());
    }
    Ok(canonical)
}

/// Load a single full-context patch without accepting a checkout path from the UI.
/// The cap applies both to inputs and to the generated patch before rendering.
pub fn full_diff_for_owner(
    store: &ManagementStore,
    owner_type: &str,
    owner_id: &str,
    repository_id: &str,
    file: &str,
) -> Result<String, String> {
    if owner_type != "workspace" {
        return Err("Change Review owner type must be workspace.".into());
    }
    let workspace = store
        .get_workspace(owner_id)
        .map_err(|e| e.to_string())?
        .ok_or("Workspace was not found.")?;
    let binding = store
        .list_workspace_repository_bindings(&workspace.id)
        .map_err(|e| e.to_string())?
        .into_iter()
        .find(|binding| {
            binding.repository_id == repository_id
                && binding.verification_status == VerificationStatus::Verified
        })
        .ok_or("Repository is not associated with this workspace.")?;
    let root = validate_repo_root(Path::new(&binding.checkout_path))?;
    full_diff_for_path(&root, file)
}

pub fn full_diff_for_path(root: &Path, file: &str) -> Result<String, String> {
    const LIMIT: u64 = 1024 * 1024;
    if file.is_empty()
        || file.len() > 4096
        || file.contains('\0')
        || !Path::new(file)
            .components()
            .all(|part| matches!(part, std::path::Component::Normal(_)))
    {
        return Err("Invalid repository-relative file path.".into());
    }
    let root = validate_repo_root(root)?;
    let target = resolve_comparison_target(&root)?.0;
    let file_path = root.join(file);
    let mut ancestor = root.clone();
    for part in Path::new(file).components() {
        ancestor.push(part);
        if fs::symlink_metadata(&ancestor)
            .map(|metadata| metadata.file_type().is_symlink())
            .unwrap_or(false)
        {
            return Err("Full context is unavailable for symbolic links.".into());
        }
    }
    if let Ok(metadata) = fs::symlink_metadata(&file_path) {
        if metadata.file_type().is_symlink() || !metadata.is_file() {
            return Err("Full context is unavailable for this file type.".into());
        }
        if metadata.len() > LIMIT {
            return Err("File exceeds the 1 MiB full-context limit.".into());
        }
    }
    let base_file = format!("{target}:{file}");
    if let Ok(kind) = git(&root, &["cat-file", "-t", &base_file]) {
        if kind != b"blob\n" {
            return Err("Full context is only available for files.".into());
        }
    }
    if let Ok(size) = git(&root, &["cat-file", "-s", &base_file]) {
        let size = String::from_utf8_lossy(&size)
            .trim()
            .parse::<u64>()
            .map_err(|_| "Could not determine base file size.")?;
        if size > LIMIT {
            return Err("Base file exceeds the 1 MiB full-context limit.".into());
        }
    }
    let literal = format!(":(literal){file}");
    let mut child = Command::new("git")
        .env("GIT_OPTIONAL_LOCKS", "0")
        .arg("-C")
        .arg(&root)
        .args([
            "--no-pager",
            "diff",
            "--no-ext-diff",
            "--no-textconv",
            "--no-renames",
            "--no-color",
            "--unified=2147483647",
            &target,
            "--",
            &literal,
        ])
        .stdout(Stdio::piped())
        .stderr(Stdio::null())
        .spawn()
        .map_err(|e| format!("Could not run Git: {e}"))?;
    let mut output = Vec::new();
    let read = child
        .stdout
        .take()
        .unwrap()
        .take(LIMIT + 1)
        .read_to_end(&mut output);
    if read.is_err() || output.len() as u64 > LIMIT {
        let _ = child.kill();
    }
    let status = child
        .wait()
        .map_err(|e| format!("Could not wait for Git: {e}"))?;
    read.map_err(|e| format!("Could not read Git diff: {e}"))?;
    if output.len() as u64 > LIMIT || output.iter().filter(|&&b| b == b'\n').count() > 20_000 {
        return Err("Diff exceeds the full-context size limit.".into());
    }
    if !status.success() {
        return Err("Could not generate full-context diff.".into());
    }
    let text = String::from_utf8(output).map_err(|_| "File is not UTF-8 text.")?;
    if text.is_empty() {
        return Err("No tracked text changes are available for this file.".into());
    }
    if is_binary_patch(&text) {
        return Err("Binary file; text diff unavailable.".into());
    }
    Ok(text)
}

/// Resolves only repository paths already associated with the requested owner,
/// then gathers each repository independently so one bad checkout cannot hide
/// valid reviews for the others.
pub fn load_for_owner(
    store: &ManagementStore,
    owner_type: &str,
    owner_id: &str,
) -> Result<Vec<ReviewRepository>, String> {
    let repositories = match owner_type {
        "workspace" => {
            let workspace = store
                .get_workspace(owner_id)
                .map_err(|error| error.to_string())?
                .ok_or_else(|| "Workspace was not found.".to_owned())?;
            store
                .list_workspace_repository_bindings(&workspace.id)
                .map_err(|error| error.to_string())?
                .into_iter()
                .filter(|binding| binding.verification_status == VerificationStatus::Verified)
                .map(|binding| (binding.repository_id, binding.checkout_path))
                .collect::<Vec<_>>()
        }
        _ => return Err("Change Review owner type must be workspace.".into()),
    };
    let mut reviews = Vec::with_capacity(repositories.len());
    for (repository_id, path) in repositories {
        let name = store
            .get_repository(&repository_id)
            .map_err(|error| error.to_string())?
            .map(|repository| repository.name)
            .unwrap_or_else(|| repository_id.clone());
        reviews.push(review_repository(&repository_id, &name, Path::new(&path)));
    }
    Ok(reviews)
}

pub fn load_for_repository_path(
    store: &ManagementStore,
    repository_id: &str,
    path: &Path,
) -> Result<Vec<ReviewRepository>, String> {
    load_for_repository_path_with_rules(store, repository_id, path, &[])
}

fn load_for_repository_path_with_rules(
    store: &ManagementStore,
    repository_id: &str,
    path: &Path,
    rules: &[crate::change_review_rules::CompiledWorkspaceRule],
) -> Result<Vec<ReviewRepository>, String> {
    load_for_repository_path_with_rules_and_overrides(store, repository_id, path, rules, &[])
}

fn load_for_repository_path_with_rules_and_overrides(
    store: &ManagementStore,
    repository_id: &str,
    path: &Path,
    rules: &[crate::change_review_rules::CompiledWorkspaceRule],
    overrides: &[crate::change_review_rules::PathCategoryOverride],
) -> Result<Vec<ReviewRepository>, String> {
    let name = store
        .get_repository(repository_id)
        .map_err(|error| error.to_string())?
        .map(|repository| repository.name)
        .unwrap_or_else(|| repository_id.to_owned());
    Ok(vec![review_repository_with_rules_and_overrides(
        repository_id,
        &name,
        path,
        rules,
        overrides,
    )])
}

pub fn load_for_ticket_repository_path(
    store: &ManagementStore,
    workspace_id: &str,
    ticket_filename: &str,
    repository_id: &str,
    path: &Path,
) -> Result<Vec<ReviewRepository>, String> {
    load_for_ticket_repository_path_with_rules(
        store,
        workspace_id,
        ticket_filename,
        repository_id,
        path,
        &[],
    )
}

pub(crate) fn load_for_ticket_repository_path_with_rules(
    store: &ManagementStore,
    workspace_id: &str,
    ticket_filename: &str,
    repository_id: &str,
    path: &Path,
    rules: &[crate::change_review_rules::CompiledWorkspaceRule],
) -> Result<Vec<ReviewRepository>, String> {
    load_for_ticket_repository_path_with_rules_and_overrides(
        store,
        workspace_id,
        ticket_filename,
        repository_id,
        path,
        rules,
        &[],
    )
}

pub(crate) fn load_for_ticket_repository_path_with_rules_and_overrides(
    store: &ManagementStore,
    workspace_id: &str,
    ticket_filename: &str,
    repository_id: &str,
    path: &Path,
    rules: &[crate::change_review_rules::CompiledWorkspaceRule],
    overrides: &[crate::change_review_rules::PathCategoryOverride],
) -> Result<Vec<ReviewRepository>, String> {
    let mut repositories = load_for_repository_path_with_rules_and_overrides(
        store,
        repository_id,
        path,
        rules,
        overrides,
    )?;
    let head_commit = current_head_commit(path)?;
    let viewed_files = store
        .sync_change_review_state(workspace_id, ticket_filename, repository_id, &head_commit)
        .map_err(|error| error.to_string())?;
    if let Some(repository) = repositories.first_mut() {
        for file in &mut repository.files {
            file.viewed = viewed_files.iter().any(|viewed| viewed == &file.path);
        }
    }
    Ok(repositories)
}

pub fn set_ticket_file_viewed(
    store: &ManagementStore,
    workspace_id: &str,
    ticket_filename: &str,
    repository_id: &str,
    path: &Path,
    file: &str,
    viewed: bool,
) -> Result<ReviewViewState, String> {
    if file.is_empty()
        || file.len() > 4096
        || file.contains('\0')
        || !Path::new(file)
            .components()
            .all(|part| matches!(part, std::path::Component::Normal(_)))
    {
        return Err("Invalid repository-relative file path.".into());
    }
    validate_repo_root(path)?;
    let head_commit = current_head_commit(path)?;
    let viewed_files = store
        .set_change_review_file_viewed(
            workspace_id,
            ticket_filename,
            repository_id,
            &head_commit,
            file,
            viewed,
        )
        .map_err(|error| error.to_string())?;
    Ok(ReviewViewState {
        head_commit,
        viewed_files,
    })
}

fn current_head_commit(path: &Path) -> Result<String, String> {
    let Ok(revision) = git(path, &["rev-parse", "--verify", "HEAD^{commit}"]) else {
        return Ok("unborn".into());
    };
    let revision = String::from_utf8_lossy(&revision).trim().to_owned();
    if revision.is_empty() {
        return Err("Could not resolve the current repository commit.".into());
    }
    Ok(revision)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::management::{NewWorkspace, WorkspaceKind};
    use tempfile::TempDir;

    #[test]
    fn pr_diff_contents_uses_merge_base_and_live_worktree_and_fails_closed() {
        let temp = TempDir::new().unwrap();
        let root = temp.path();
        let run = |args: &[&str]| {
            let output = Command::new("git")
                .arg("-C")
                .arg(root)
                .args(args)
                .output()
                .unwrap();
            assert!(
                output.status.success(),
                "{}",
                String::from_utf8_lossy(&output.stderr)
            );
            String::from_utf8(output.stdout).unwrap().trim().to_owned()
        };
        run(&["init", "-b", "main"]);
        run(&["config", "user.name", "Test"]);
        run(&["config", "user.email", "test@example.invalid"]);
        std::fs::write(root.join("file.txt"), "base\n").unwrap();
        run(&["add", "."]);
        run(&["commit", "-m", "base"]);
        let base = run(&["rev-parse", "HEAD"]);
        std::fs::write(root.join("file.txt"), "head\n").unwrap();
        run(&["commit", "-am", "head"]);
        let head = run(&["rev-parse", "HEAD"]);
        std::fs::write(root.join("file.txt"), "live\n").unwrap();
        assert_eq!(
            pull_request_diff_contents(root, &base, &head, "file.txt").unwrap(),
            ("base\n".into(), "live\n".into())
        );
        assert!(pull_request_diff_contents(root, &base, &"a".repeat(40), "file.txt").is_err());
        assert!(pull_request_diff_contents(root, &base, &head, "../outside").is_err());
        #[cfg(unix)]
        {
            std::os::unix::fs::symlink("file.txt", root.join("link.txt")).unwrap();
            assert!(pull_request_diff_contents(root, &base, &head, "link.txt").is_err());
        }
    }

    #[test]
    fn binary_patch_detection_ignores_source_lines() {
        let patch = "diff --git a/file b/file\n--- a/file\n+++ b/file\n@@ -1 +1,2 @@\n+Binary files are useful\n+GIT binary patch\n";
        assert!(!is_binary_patch(patch));
        assert!(is_binary_patch(
            "diff --git a/file b/file\nBinary files a/file and b/file differ\n"
        ));
        assert!(is_binary_patch(
            "diff --git a/file b/file\nGIT binary patch\nliteral 1\n"
        ));
    }

    #[cfg(target_os = "linux")]
    #[test]
    fn attribute_write_failure_reaps_child_and_joins_reader() {
        use std::sync::{
            atomic::{AtomicBool, Ordering},
            Arc,
        };
        for no_replace_objects in [false, true] {
            let mut child = Command::new("sleep")
                .arg("60")
                .stdout(Stdio::piped())
                .spawn()
                .unwrap();
            let pid = child.id();
            let mut stdout = child.stdout.take().unwrap();
            let joined = Arc::new(AtomicBool::new(false));
            let reader_joined = Arc::clone(&joined);
            let reader = std::thread::spawn(move || {
                let mut output = Vec::new();
                let result = stdout.read_to_end(&mut output).map(|_| output);
                reader_joined.store(true, Ordering::SeqCst);
                result
            });
            let error = finish_attribute_inspection(
                child,
                reader,
                Err(std::io::ErrorKind::BrokenPipe.into()),
                no_replace_objects,
            )
            .unwrap_err();
            assert_eq!(
                error,
                if no_replace_objects {
                    PR_INSPECTION_ERROR
                } else {
                    "Could not provide repository paths for generated-attribute inspection."
                }
            );
            assert!(joined.load(Ordering::SeqCst));
            assert!(!Path::new(&format!("/proc/{pid}")).exists());
        }
    }

    #[test]
    fn pr_inspection_does_not_lazy_fetch_partial_clone_blobs() {
        fn run(root: &Path, args: &[&str]) -> String {
            let output = Command::new("git")
                .arg("-C")
                .arg(root)
                .args(args)
                .env("GIT_CONFIG_NOSYSTEM", "1")
                .env("GIT_CONFIG_GLOBAL", "/dev/null")
                .output()
                .unwrap();
            assert!(
                output.status.success(),
                "fixture Git failed: {}",
                String::from_utf8_lossy(&output.stderr)
            );
            String::from_utf8(output.stdout).unwrap().trim().to_owned()
        }
        let dir = TempDir::new().unwrap();
        let source = dir.path().join("source");
        fs::create_dir(&source).unwrap();
        run(&source, &["init", "-q"]);
        run(&source, &["config", "user.name", "Fixture"]);
        run(
            &source,
            &["config", "user.email", "fixture@example.invalid"],
        );
        run(&source, &["config", "uploadpack.allowFilter", "true"]);
        fs::write(source.join("file.txt"), "before\n").unwrap();
        run(&source, &["add", "."]);
        run(&source, &["commit", "-q", "-m", "base"]);
        let base = run(&source, &["rev-parse", "HEAD"]);
        fs::write(source.join("file.txt"), "after\n").unwrap();
        run(&source, &["commit", "-qam", "head"]);
        let head = run(&source, &["rev-parse", "HEAD"]);
        let blob = run(&source, &["rev-parse", "HEAD:file.txt"]);
        let clone = dir.path().join("clone");
        let url = format!("file://{}", source.display());
        run(
            dir.path(),
            &[
                "clone",
                "-q",
                "--filter=blob:none",
                "--no-checkout",
                &url,
                clone.to_str().unwrap(),
            ],
        );

        let error = pr_git_bounded(&clone, &["cat-file", "-e", &blob], 128).unwrap_err();
        assert!(error.contains("fetch missing objects"));
        let review =
            review_pull_request("repo", "Repo", &clone, 1, &base, &head, &[], &[]).unwrap();
        assert_eq!(review.files.len(), 1);
        assert!(review.files[0]
            .diff_error
            .as_deref()
            .unwrap()
            .contains("fetch missing objects"));
        // The inspection must not have fetched the blob, even though origin can supply it.
        assert!(pr_git_bounded(&clone, &["cat-file", "-e", &blob], 128).is_err());
        assert!(Command::new("git")
            .arg("-C")
            .arg(&clone)
            .args(["cat-file", "-e", &blob])
            .status()
            .unwrap()
            .success());
    }

    // Opt in: creates 1,000 files and launches approximately 1,000 Git processes.
    // Run with: cargo test --lib measure_pull_request_review -- --ignored --nocapture
    #[test]
    #[ignore]
    fn measure_pull_request_review() {
        fn fixture_git(root: &Path, args: &[&str]) -> String {
            let output = Command::new("git")
                .arg("-C")
                .arg(root)
                .args(args)
                .env("GIT_CONFIG_NOSYSTEM", "1")
                .env("GIT_CONFIG_GLOBAL", "/dev/null")
                .output()
                .unwrap();
            assert!(
                output.status.success(),
                "git fixture command failed: {}",
                String::from_utf8_lossy(&output.stderr)
            );
            String::from_utf8(output.stdout).unwrap().trim().to_owned()
        }

        let dir = TempDir::new().unwrap();
        let root = dir.path();
        fixture_git(root, &["init", "-q"]);
        fixture_git(root, &["config", "user.name", "Performance fixture"]);
        fixture_git(root, &["config", "user.email", "fixture@example.invalid"]);
        fixture_git(root, &["commit", "-q", "--allow-empty", "-m", "base"]);
        let base = fixture_git(root, &["rev-parse", "HEAD"]);
        let git_version = Command::new("git").arg("--version").output().unwrap();
        println!(
            "environment: os={} arch={} git={} profile=debug; single sample; local objects; fixture setup excluded",
            std::env::consts::OS,
            std::env::consts::ARCH,
            String::from_utf8_lossy(&git_version.stdout).trim()
        );
        let mut previous = 0;
        for count in [10, 100, 1000] {
            for index in previous..count {
                fs::write(
                    root.join(format!("file-{index:04}.txt")),
                    "small changed file\n",
                )
                .unwrap();
            }
            fixture_git(root, &["add", "."]);
            fixture_git(root, &["commit", "-q", "-m", "changes"]);
            let head = fixture_git(root, &["rev-parse", "HEAD"]);
            let start = std::time::Instant::now();
            let review =
                review_pull_request("fixture", "fixture", root, 1, &base, &head, &[], &[]).unwrap();
            let elapsed = start.elapsed();
            assert_eq!(review.files.len(), count);
            assert!(
                review.comparison_error.is_none(),
                "{:?}",
                review.comparison_error
            );
            assert!(review
                .files
                .iter()
                .all(|file| file.diff.is_some() && file.diff_error.is_none()));
            println!(
                "small files={count} returned={} patches={} elapsed_ms={:.3} git_processes_expected={} (1 per patch + 8 fixed)",
                review.files.len(),
                review.files.iter().filter(|file| file.diff.is_some()).count(),
                elapsed.as_secs_f64() * 1000.0,
                count + 8
            );
            previous = count;
        }
        fs::write(root.join("oversized.txt"), "x\n".repeat(600_000)).unwrap();
        fixture_git(root, &["add", "oversized.txt"]);
        fixture_git(root, &["commit", "-q", "-m", "oversized"]);
        let large_head = fixture_git(root, &["rev-parse", "HEAD"]);
        let small_head = fixture_git(root, &["rev-parse", "HEAD^"]);
        let start = std::time::Instant::now();
        let review = review_pull_request(
            "fixture",
            "fixture",
            root,
            1,
            &small_head,
            &large_head,
            &[],
            &[],
        )
        .unwrap();
        let elapsed = start.elapsed();
        assert_eq!(review.files.len(), 1);
        assert_eq!(
            review.files[0].diff_error.as_deref(),
            Some("Git output exceeds the review limit.")
        );
        println!(
            "oversized input_bytes=1200000 files={} errors=1 elapsed_ms={:.3} git_processes_expected=9",
            review.files.len(),
            elapsed.as_secs_f64() * 1000.0
        );
    }

    #[test]
    fn generated_attribute_lookup_failure_is_visible_on_repository_result() {
        let mut error = Some("Base comparison unavailable.".to_owned());
        append_comparison_warning(
            &mut error,
            "Generated-file classification unavailable: git check-attr failed".into(),
        );
        let message = error.unwrap();
        assert!(message.contains("Base comparison unavailable."));
        assert!(message.contains("Generated-file classification unavailable"));
    }

    #[test]
    fn classifies_review_layers_by_explicit_file_conventions() {
        assert_eq!(
            classify_layers(".agents/skills/ui-component-design/SKILL.md", None),
            vec![ReviewLayer::AgentAssets]
        );
        assert_eq!(
            classify_layers("src/view.test.ts", None),
            vec![ReviewLayer::Tests]
        );
        for path in [
            "src/Button.stories.ts",
            "src/Button.stories.tsx",
            "src/Button.stories.js",
            "src/Button.stories.jsx",
            "src/.stories.ts",
            "src/Button.Stories.mdx",
        ] {
            assert_eq!(
                classify_layers(path, None),
                vec![ReviewLayer::Tests],
                "{path}"
            );
        }
        assert_eq!(
            classify_layers("tests/widget.css", None),
            vec![ReviewLayer::Tests]
        );
        assert_eq!(
            classify_layers("internal/server_test.go", None),
            vec![ReviewLayer::Tests]
        );
        assert_eq!(
            classify_layers("src/server.rs", Some("+#[cfg(test)]")),
            vec![ReviewLayer::SourceCode]
        );
        assert_eq!(
            classify_layers("package.json", None),
            vec![ReviewLayer::Dependencies]
        );
        assert_eq!(
            classify_layers(".github/workflows/check.yml", None),
            vec![ReviewLayer::ConfigCi]
        );
        assert_eq!(
            classify_layers("tools/format.rs", None),
            vec![ReviewLayer::SourceCode]
        );
        assert_eq!(
            classify_layers("scripts/check.sh", None),
            vec![ReviewLayer::ConfigCi]
        );
        assert_eq!(
            classify_layers("docs/guide.md", None),
            vec![ReviewLayer::Docs]
        );
        assert_eq!(
            classify_layers("src/generated/api.rs", None),
            vec![ReviewLayer::Generated]
        );
        assert_eq!(
            classify_layers("tests/snapshot.json", None),
            vec![ReviewLayer::Tests]
        );
        assert_eq!(
            classify_layers("testdata/sample.json", None),
            vec![ReviewLayer::DataFixtures]
        );
        assert_eq!(
            classify_layers("src/snapshot.json", None),
            vec![ReviewLayer::DataFixtures]
        );
        assert_eq!(
            classify_layers("tsconfig.json", None),
            vec![ReviewLayer::ConfigCi]
        );
        assert_eq!(
            classify_layers("src/component.css", None),
            vec![ReviewLayer::SourceCode]
        );
        assert_eq!(
            classify_layers("src/component.rs", None),
            vec![ReviewLayer::SourceCode]
        );
        assert_eq!(
            classify_layers("src/component.js", None),
            vec![ReviewLayer::SourceCode]
        );
    }

    #[test]
    fn agent_assets_take_precedence_over_tests_and_fixtures() {
        for path in [
            "plugins/.opencode/plugins/agent-loop/tests/loop.test.js",
            "plugins/.opencode/plugins/agent-loop/fixtures/input.json",
            ".agents/skills/review/tests/review.test.ts",
            ".agents/skills/review/fixtures/example.json",
        ] {
            assert_eq!(
                classify_layers(path, None),
                vec![ReviewLayer::AgentAssets],
                "expected Agent assets: {path}"
            );
        }
    }

    #[test]
    fn ordinary_tests_and_fixtures_keep_their_categories() {
        for (path, expected) in [
            ("tests/loop.test.js", ReviewLayer::Tests),
            ("src/loop.test.js", ReviewLayer::Tests),
            ("fixtures/input.json", ReviewLayer::DataFixtures),
            ("tests/fixtures/input.json", ReviewLayer::DataFixtures),
        ] {
            assert_eq!(classify_layers(path, None), vec![expected], "{path}");
        }
    }

    #[test]
    fn story_test_convention_keeps_existing_precedence() {
        use crate::change_review_rules::{OverrideScope, PathCategoryOverride};

        let rules = crate::change_review_rules::compile_matchers(&[]).unwrap();
        let path = "src/Button.stories.tsx";
        assert_eq!(
            classify_workspace_path_with_generated(path, &rules, true),
            ReviewLayer::Generated
        );
        let overrides = [PathCategoryOverride {
            repository_id: "repo".into(),
            path: path.into(),
            category_id: ReviewLayer::Docs,
            scope: OverrideScope::File,
        }];
        assert_eq!(
            classify_layers_with_rules(
                path,
                None,
                &rules,
                true,
                "repo",
                &overrides,
                &Default::default()
            ),
            vec![ReviewLayer::Docs]
        );
    }

    #[test]
    fn manual_overrides_win_for_agent_asset_tests_and_fixtures() {
        use crate::change_review_rules::{OverrideScope, PathCategoryOverride};

        let overrides = vec![
            PathCategoryOverride {
                repository_id: "repo".into(),
                path: "plugins/.opencode/plugins/agent-loop/tests".into(),
                scope: OverrideScope::Directory,
                category_id: ReviewLayer::Tests,
            },
            PathCategoryOverride {
                repository_id: "repo".into(),
                path: ".agents/skills/review/fixtures/example.json".into(),
                scope: OverrideScope::File,
                category_id: ReviewLayer::DataFixtures,
            },
        ];
        for (path, expected) in [
            (
                "plugins/.opencode/plugins/agent-loop/tests/loop.test.js",
                ReviewLayer::Tests,
            ),
            (
                ".agents/skills/review/fixtures/example.json",
                ReviewLayer::DataFixtures,
            ),
        ] {
            assert_eq!(
                classify_layers_with_rules(
                    path,
                    None,
                    &[],
                    false,
                    "repo",
                    &overrides,
                    &Default::default()
                ),
                vec![expected],
                "{path}"
            );
        }
    }

    #[test]
    fn agent_assets_use_recognized_tool_conventions_without_swallowing_docs_or_code() {
        for path in [
            ".agents/rules/rust/change-review-classification.md",
            "AGENTS.md",
            "CLAUDE.md",
            ".claude/skills/review/SKILL.md",
            ".claude/agents/reviewer.md",
            ".claude/commands/review.md",
            ".claude-plugin/plugin.json",
            ".claude-plugin/marketplace.json",
            ".opencode/agents/reviewer.md",
            ".opencode/skills/review/SKILL.md",
            ".opencode/commands/review.md",
            ".opencode/plugins/local/index.ts",
            "plugins/ag2-agent-builder/.claude-plugin/plugin.json",
            "plugins/.opencode/skills/ticket-management/SKILL.md",
            "plugins/.opencode/plugins/agent-loop/index.js",
        ] {
            assert_eq!(
                classify_layers(path, None),
                vec![ReviewLayer::AgentAssets],
                "expected Agent assets: {path}"
            );
        }
        let marketplace_paths = [
            "plugins/ag2-agent-builder/.claude-plugin/plugin.json".to_owned(),
            "plugins/ag2-agent-builder/agents/ag2-architect.md".to_owned(),
            "plugins/ag2-agent-builder/commands/new-agent.md".to_owned(),
            ".claude-plugin/plugin.json".to_owned(),
            "agents/ag2-architect.md".to_owned(),
            "commands/new-agent.md".to_owned(),
        ]
        .into_iter()
        .collect::<std::collections::HashSet<_>>();
        for path in [
            "plugins/ag2-agent-builder/agents/ag2-architect.md",
            "plugins/ag2-agent-builder/commands/new-agent.md",
            "agents/ag2-architect.md",
            "commands/new-agent.md",
        ] {
            assert_eq!(
                classify_layers_with_inventory(path, None, &marketplace_paths),
                vec![ReviewLayer::AgentAssets]
            );
        }
        assert_eq!(
            classify_layers_with_inventory(
                "plugins/ag2-agent-builder/agents/reviewer.test.ts",
                None,
                &marketplace_paths,
            ),
            vec![ReviewLayer::AgentAssets],
            "recognized plugin tests stay with Agent assets"
        );
        for path in [
            "plugins/ag2-agent-builder/skills/review/settings.json",
            "skills/review/settings.json",
        ] {
            assert_eq!(
                classify_layers_with_inventory(path, None, &marketplace_paths),
                vec![ReviewLayer::AgentAssets],
                "generic JSON fallback must not hide plugin assets: {path}"
            );
        }
        assert_eq!(
            classify_layers_with_inventory(
                "plugins/ag2-agent-builder/skills/review/fixtures/example.json",
                None,
                &marketplace_paths,
            ),
            vec![ReviewLayer::AgentAssets],
            "recognized plugin fixtures stay with Agent assets"
        );
        assert_eq!(
            classify_layers_with_inventory(
                "plugins/random/agents/notes.md",
                None,
                &std::collections::HashSet::new(),
            ),
            vec![ReviewLayer::Docs],
            "plugin component paths require plugin metadata"
        );
        assert_eq!(
            classify_layers("docs/architecture.md", None),
            vec![ReviewLayer::Docs]
        );
        assert_eq!(
            classify_layers("src/agents/worker.ts", None),
            vec![ReviewLayer::SourceCode]
        );
        assert_eq!(
            classify_layers(".opencode/src/worker.ts", None),
            vec![ReviewLayer::SourceCode]
        );
        assert_eq!(
            classify_layers("plugins/.opencode/src/worker.ts", None),
            vec![ReviewLayer::SourceCode]
        );
        assert_eq!(
            classify_layers("opencode/other/product-guide.md", None),
            vec![ReviewLayer::Docs]
        );
        assert_eq!(
            classify_layers("plugins/random/src/worker.ts", None),
            vec![ReviewLayer::SourceCode]
        );
    }

    #[test]
    fn shared_inventory_classification_matches_slice_api() {
        let paths = vec![
            ".claude-plugin/plugin.json".to_owned(),
            "agents/reviewer.md".to_owned(),
            "agents/reviewer.md".to_owned(),
        ];
        let inventory = paths.iter().cloned().collect();
        for (path, generated, expected) in [
            ("agents/reviewer.md", false, ReviewLayer::AgentAssets),
            ("agents/reviewer.md", true, ReviewLayer::Generated),
            ("src/main.rs", false, ReviewLayer::SourceCode),
        ] {
            assert_eq!(
                classify_workspace_path_with_inventory_set(path, &[], generated, &inventory),
                expected
            );
            assert_eq!(
                classify_workspace_path_with_inventory(path, &[], generated, &paths),
                expected
            );
        }
        let empty = Default::default();
        assert_eq!(
            classify_workspace_path_with_inventory_set("agents/reviewer.md", &[], false, &empty),
            ReviewLayer::Docs
        );
    }

    #[test]
    fn removed_claude_plugin_manifest_is_not_inventory_evidence() {
        let repository = tempfile::tempdir().unwrap();
        let manifest = ".claude-plugin/plugin.json";
        let component = "agents/reviewer.md";
        fs::create_dir_all(repository.path().join(".claude-plugin")).unwrap();
        fs::create_dir_all(repository.path().join("agents")).unwrap();
        fs::write(repository.path().join(manifest), "{}").unwrap();
        fs::write(repository.path().join(component), "# Review").unwrap();
        let mut paths = [manifest.to_owned(), component.to_owned()]
            .into_iter()
            .collect::<std::collections::HashSet<_>>();

        retain_existing_inventory_paths(repository.path(), &mut paths);
        assert!(paths.contains(manifest));
        fs::remove_file(repository.path().join(manifest)).unwrap();
        retain_existing_inventory_paths(repository.path(), &mut paths);
        assert!(!paths.contains(manifest));
        assert!(paths.contains(component));
        assert_eq!(
            classify_layers_with_inventory(component, None, &paths),
            vec![ReviewLayer::Docs],
            "without its manifest, the component falls back to ordinary path classification"
        );
    }

    #[test]
    fn manual_file_override_precedes_generated_and_workspace_classification() {
        let overrides = [crate::change_review_rules::PathCategoryOverride {
            repository_id: "repo-1".into(),
            path: "src/generated/client.rs".into(),
            scope: crate::change_review_rules::OverrideScope::File,
            category_id: ReviewLayer::AgentAssets,
        }];
        assert_eq!(
            classify_layers_with_rules(
                "src/generated/client.rs",
                None,
                &[],
                true,
                "repo-1",
                &overrides,
                &Default::default(),
            ),
            vec![ReviewLayer::AgentAssets]
        );
        assert_eq!(
            classify_layers_with_rules(
                "src/generated/client.rs",
                None,
                &[],
                true,
                "other-repo",
                &overrides,
                &Default::default(),
            ),
            vec![ReviewLayer::Generated],
            "same relative path in another repository keeps automatic classification"
        );
    }

    #[test]
    fn classifies_configuration_paths_from_the_discovery_preview_as_config_ci() {
        let paths = vec![
            "app/jsconfig.json".into(),
            "app/src-tauri/capabilities/main.json".into(),
            "app/src-tauri/tauri.conf.json".into(),
            "app/eslint.config.js".into(),
            ".gitignore".into(),
            ".agents/skills/ui-component-design/SKILL.md".into(),
            "docs/architecture.md".into(),
            "src/agents/worker.ts".into(),
            "plugins/ag2-agent-builder/agents/ag2-architect.md".into(),
            "plugins/ag2-agent-builder/commands/new-agent.md".into(),
            "plugins/ag2-agent-builder/.claude-plugin/plugin.json".into(),
            "plugins/ag2-agent-builder/src/agent.ts".into(),
            "plugins/.opencode/plugins/agent-loop/index.js".into(),
            "plugins/.opencode/skills/ticket-management/SKILL.md".into(),
        ];
        let inventory = crate::change_review_rules::PathInventory {
            technology_profile: Vec::new(),
            omitted_trees: Vec::new(),
            paths,
            generated_paths: Vec::new(),
            truncated: false,
        };
        let preview = crate::change_review_rules::discovery_result(
            crate::change_review_rules::DiscoveryProposal {
                schema_version: 1,
                workspace_rules: Vec::new(),
            },
            &inventory,
        )
        .unwrap()
        .preview;
        let count = |category_id| {
            preview
                .iter()
                .find(|category| category.category_id == category_id)
                .unwrap()
                .count
        };
        assert_eq!(count(ReviewLayer::ConfigCi), 5);
        assert_eq!(count(ReviewLayer::AgentAssets), 6);
        assert_eq!(count(ReviewLayer::Docs), 1);
        assert_eq!(count(ReviewLayer::SourceCode), 2);
        assert_eq!(count(ReviewLayer::DataFixtures), 0);
        assert_eq!(count(ReviewLayer::OtherChanges), 0);
    }

    #[test]
    fn classifies_exactly_one_path_category_and_uses_other_as_a_catch_all() {
        assert_eq!(
            classify_layers("AGENTS.md", None),
            vec![ReviewLayer::AgentAssets]
        );
        assert_eq!(
            classify_layers("src/format.rs", Some("-  \n+\n")),
            vec![ReviewLayer::SourceCode]
        );
        assert_eq!(
            classify_layers("src/blank-line.rs", Some("-\n+  \n")),
            vec![ReviewLayer::SourceCode]
        );
        assert_eq!(
            classify_layers("src/content.rs", Some("-let x = 1;\n+letx = 1;\n")),
            vec![ReviewLayer::SourceCode]
        );
        assert_eq!(
            classify_layers("src/indent.rs", Some("-  let x = 1;\n+let x = 1;\n")),
            vec![ReviewLayer::SourceCode]
        );
        assert_eq!(
            classify_layers("fixtures/example.json", None),
            vec![ReviewLayer::DataFixtures]
        );
        assert_eq!(
            classify_layers("Cargo.lock", None),
            vec![ReviewLayer::Lockfiles]
        );
        assert_eq!(
            classify_layers("assets/archive.bin", None),
            vec![ReviewLayer::OtherChanges]
        );
        assert_eq!(ALL_REVIEW_LAYERS.len(), 10);
    }

    fn run(path: &Path, args: &[&str]) {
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
    }

    fn repository() -> TempDir {
        let dir = tempfile::tempdir().unwrap();
        run(dir.path(), &["init", "-q", "-b", "main"]);
        run(dir.path(), &["config", "user.email", "test@example.com"]);
        run(dir.path(), &["config", "user.name", "Review Test"]);
        fs::write(dir.path().join("tracked.txt"), "base\n").unwrap();
        run(dir.path(), &["add", "."]);
        run(dir.path(), &["commit", "-qm", "base"]);
        run(
            dir.path(),
            &["update-ref", "refs/remotes/origin/main", "HEAD"],
        );
        dir
    }

    #[test]
    fn workspace_diff_honors_textconv_while_pull_request_diff_disables_it() {
        let dir = repository();
        let root = dir.path();
        fs::write(root.join(".gitattributes"), "tracked.txt diff=fixture\n").unwrap();
        run(
            root,
            &["config", "diff.fixture.textconv", "sed s/^/converted-/"],
        );
        run(root, &["add", ".gitattributes"]);
        run(root, &["commit", "-qm", "configure diff"]);
        let base = current_head_commit(root).unwrap();
        fs::write(root.join("tracked.txt"), "changed\n").unwrap();

        let (diff, error) = diff_for(root, "tracked.txt", "modified", Some("HEAD"), None);
        assert!(error.is_none(), "{error:?}");
        assert!(diff.unwrap().contains("+converted-changed"));

        run(root, &["add", "tracked.txt"]);
        run(root, &["commit", "-qm", "change"]);
        let head = current_head_commit(root).unwrap();
        let review = review_pull_request("repo", "Repo", root, 1, &base, &head, &[], &[]).unwrap();
        let diff = review
            .files
            .iter()
            .find(|file| file.path == "tracked.txt")
            .unwrap()
            .diff
            .as_ref()
            .unwrap();
        assert!(diff.contains("+changed"));
        assert!(!diff.contains("converted-"));
    }

    #[test]
    fn pull_request_review_live_uses_tracked_edits_and_untracked_files() {
        let dir = repository();
        let root = dir.path();
        let base = current_head_commit(root).unwrap();
        fs::write(root.join("tracked.txt"), "pr version\n").unwrap();
        run(root, &["add", "tracked.txt"]);
        run(root, &["commit", "-qm", "pr change"]);
        let head = current_head_commit(root).unwrap();
        fs::write(root.join("tracked.txt"), "live editor contents\n").unwrap();
        fs::write(root.join("new-live.txt"), "untracked editor contents\n").unwrap();

        let review =
            review_pull_request_live("repo", "Repo", root, 1, &base, &head, &[], &[]).unwrap();
        let tracked = review
            .files
            .iter()
            .find(|file| file.path == "tracked.txt")
            .unwrap();
        let tracked_diff = tracked.diff.as_deref().unwrap();
        assert!(tracked_diff.contains("+live editor contents"));
        assert!(!tracked_diff.contains("+pr version"));
        let untracked = review
            .files
            .iter()
            .find(|file| file.path == "new-live.txt")
            .unwrap();
        assert_eq!(untracked.status, "changed");
        assert!(untracked
            .diff
            .as_deref()
            .unwrap()
            .contains("+untracked editor contents"));
    }

    #[test]
    fn pull_request_review_ignores_dirty_workspace_and_live_mode_uses_matching_checkout() {
        let dir = repository();
        let root = dir.path();
        let base = current_head_commit(root).unwrap();
        fs::write(root.join("pr.txt"), "committed PR contents\n").unwrap();
        run(root, &["add", "pr.txt"]);
        run(root, &["commit", "-qm", "PR change"]);
        let head = current_head_commit(root).unwrap();
        fs::write(root.join("tracked.txt"), "dirty base checkout\n").unwrap();
        fs::write(root.join("pr.txt"), "live matching checkout\n").unwrap();

        let immutable =
            review_pull_request("repo", "Repo", root, 1, &base, &head, &[], &[]).unwrap();
        assert_eq!(immutable.files.len(), 1);
        assert_eq!(immutable.files[0].path, "pr.txt");
        assert!(immutable.files[0]
            .diff
            .as_deref()
            .unwrap()
            .contains("+committed PR contents"));
        assert!(!immutable.files[0]
            .diff
            .as_deref()
            .unwrap()
            .contains("live matching"));

        let live =
            review_pull_request_live("repo", "Repo", root, 1, &base, &head, &[], &[]).unwrap();
        let file = live
            .files
            .iter()
            .find(|file| file.path == "pr.txt")
            .unwrap();
        assert!(file
            .diff
            .as_deref()
            .unwrap()
            .contains("+live matching checkout"));
    }

    #[test]
    fn live_untracked_diff_bounds_input_and_rejects_symlinks_and_fifos() {
        let dir = repository();
        let root = dir.path();
        fs::write(root.join("large.txt"), vec![b'x'; 1024 * 1024 + 1]).unwrap();
        let oversized = untracked_diff_for(root, "large.txt", 1024 * 1024);
        assert!(oversized.0.is_none());
        assert!(oversized.1.unwrap().contains("larger than 1 MiB"));

        #[cfg(unix)]
        {
            use std::os::unix::fs::symlink;
            use std::os::unix::ffi::OsStrExt;
            let outside = dir.path().parent().unwrap().join("outside-review-file");
            fs::write(&outside, "outside secret").unwrap();
            symlink(&outside, root.join("outside-link")).unwrap();
            let linked = untracked_diff_for(root, "outside-link", 1024 * 1024);
            assert!(linked.0.is_none());
            assert!(linked.1.unwrap().contains("Symbolic links"));
            let _ = fs::remove_file(&outside);

            let fifo = root.join("pipe");
            let path = std::ffi::CString::new(fifo.as_os_str().as_bytes()).unwrap();
            assert_eq!(unsafe { libc::mkfifo(path.as_ptr(), 0o600) }, 0);
            let start = std::time::Instant::now();
            let result = untracked_diff_for(root, "pipe", 1024 * 1024);
            assert!(start.elapsed() < std::time::Duration::from_secs(1));
            assert!(result.0.is_none());
        }
    }

    #[test]
    fn live_untracked_patches_count_toward_aggregate_budget() {
        let dir = repository();
        let root = dir.path();
        let base = current_head_commit(root).unwrap();
        fs::write(root.join("pr.txt"), "PR\n").unwrap();
        run(root, &["add", "pr.txt"]);
        run(root, &["commit", "-qm", "PR change"]);
        let head = current_head_commit(root).unwrap();
        for index in 0..10 {
            fs::write(root.join(format!("live-{index}.txt")), vec![b'x'; 900_000]).unwrap();
        }
        let review = review_pull_request_live("repo", "Repo", root, 1, &base, &head, &[], &[]).unwrap();
        let rejected = review.files.iter().filter(|file| file.diff_error.as_deref() == Some("Pull request patch budget exceeded.")).count();
        assert!(rejected > 0);
        let included: usize = review.files.iter().filter_map(|file| file.diff.as_ref()).map(String::len).sum();
        assert!(included <= 8 * 1024 * 1024);
    }

    #[cfg(target_os = "linux")]
    #[test]
    fn pr_fetch_deadline_and_success_clean_up_descendants() {
        use std::time::{Duration, Instant};

        for (script, should_timeout) in [
            ("sleep 60 & echo $! > \"$1\"; wait", true),
            ("sleep 60 & echo $! > \"$1\"; exit 0", false),
        ] {
            let dir = tempfile::tempdir().unwrap();
            let pid_file = dir.path().join("pid");
            let mut command = Command::new("sh");
            command.args(["-c", script, "fetch-test"]).arg(&pid_file);
            let start = Instant::now();
            let result = pr_fetch_with_timeout(&mut command, Duration::from_millis(300));
            assert_eq!(result.is_err(), should_timeout);
            assert!(start.elapsed() < Duration::from_secs(5));
            if should_timeout {
                assert!(result.unwrap_err().contains("timed out"));
            }
            let pid: u32 = fs::read_to_string(pid_file)
                .unwrap()
                .trim()
                .parse()
                .unwrap();
            let deadline = Instant::now() + Duration::from_secs(2);
            loop {
                let stat = fs::read_to_string(format!("/proc/{pid}/stat"));
                if stat.as_ref().map_or(true, |s| {
                    s.rsplit_once(") ")
                        .is_some_and(|(_, rest)| rest.starts_with('Z'))
                }) {
                    break;
                }
                assert!(
                    Instant::now() < deadline,
                    "fetch descendant survived cleanup"
                );
                std::thread::sleep(Duration::from_millis(10));
            }
        }
    }

    #[test]
    fn pull_request_review_fetches_fork_ref_and_preserves_checkout() {
        let remote = repository();
        let root = remote.path();
        let ancestor = current_head_commit(root).unwrap();
        fs::write(root.join("base-only.txt"), "base\n").unwrap();
        run(root, &["add", "."]);
        run(root, &["commit", "-qm", "base advance"]);
        let base = current_head_commit(root).unwrap();
        run(root, &["checkout", "-qb", "fork", &ancestor]);
        fs::write(root.join("pr.js"), "pull request\n").unwrap();
        fs::write(root.join(".gitattributes"), "*.js linguist-generated\n").unwrap();
        run(root, &["add", "."]);
        run(root, &["commit", "-qm", "fork change"]);
        let head = current_head_commit(root).unwrap();
        run(root, &["update-ref", "refs/pull/42/head", &head]);
        run(root, &["checkout", "-q", "main"]);
        let checkout = tempfile::tempdir().unwrap();
        run(checkout.path(), &["init", "-q"]);
        run(
            checkout.path(),
            &["remote", "add", "origin", root.to_str().unwrap()],
        );
        run(checkout.path(), &["fetch", "-q", "origin", "main"]);
        run(
            checkout.path(),
            &["checkout", "-q", "-b", "main", "FETCH_HEAD"],
        );
        fs::write(checkout.path().join("base-only.txt"), "dirty\n").unwrap();
        let before = git(checkout.path(), &["status", "--porcelain=v1"]).unwrap();
        let refs = git(checkout.path(), &["show-ref"]).unwrap();
        let fetch_head = fs::read(checkout.path().join(".git/FETCH_HEAD")).unwrap();
        let review =
            review_pull_request("repo", "Repo", checkout.path(), 42, &base, &head, &[], &[])
                .unwrap();
        assert_eq!(review.merge_base.as_deref(), Some(ancestor.as_str()));
        assert!(!review.files.iter().any(|file| file.path == "base-only.txt"));
        let file = review
            .files
            .iter()
            .find(|file| file.path == "pr.js")
            .unwrap();
        assert!(file.diff.as_deref().unwrap().contains("+pull request"));
        if review.comparison_error.is_none() {
            assert_eq!(file.layers, vec![ReviewLayer::Generated]);
        }
        assert_eq!(
            git(checkout.path(), &["status", "--porcelain=v1"]).unwrap(),
            before
        );
        assert_eq!(git(checkout.path(), &["show-ref"]).unwrap(), refs);
        assert_eq!(
            fs::read(checkout.path().join(".git/FETCH_HEAD")).unwrap(),
            fetch_head
        );
        assert!(review_pull_request(
            "repo",
            "Repo",
            checkout.path(),
            42,
            "--bad",
            &head,
            &[],
            &[]
        )
        .is_err());
    }

    #[test]
    fn pull_request_review_ignores_replace_refs_and_limits_patches() {
        let dir = repository();
        let root = dir.path();
        let base = current_head_commit(root).unwrap();
        fs::write(root.join("large.txt"), "x".repeat(1_100_000)).unwrap();
        fs::write(root.join("small.txt"), "real head\n").unwrap();
        run(root, &["add", "."]);
        run(root, &["commit", "-qm", "head"]);
        let head = current_head_commit(root).unwrap();
        run(root, &["replace", &head, &base]);
        let review = review_pull_request("repo", "Repo", root, 1, &base, &head, &[], &[]).unwrap();
        let large = review.files.iter().find(|f| f.path == "large.txt").unwrap();
        assert!(large.diff.is_none());
        assert!(large.diff_error.as_ref().unwrap().contains("limit"));
        let small = review.files.iter().find(|f| f.path == "small.txt").unwrap();
        assert!(small.diff.as_ref().unwrap().contains("+real head"));
    }

    #[test]
    fn workspace_git_and_attributes_honor_replace_refs() {
        let dir = repository();
        let root = dir.path();
        fs::write(root.join(".gitattributes"), "*.js linguist-generated\n").unwrap();
        run(root, &["add", "."]);
        run(root, &["commit", "-qm", "generated attributes"]);
        let generated_commit = current_head_commit(root).unwrap();
        fs::write(root.join(".gitattributes"), "*.js -linguist-generated\n").unwrap();
        run(root, &["add", "."]);
        run(root, &["commit", "-qm", "ordinary attributes"]);
        let head = current_head_commit(root).unwrap();
        run(root, &["replace", &head, &generated_commit]);
        let show = git(root, &["show", "HEAD:.gitattributes"]).unwrap();
        assert_eq!(show, b"*.js linguist-generated\n");
        let paths = || ["example.js".to_owned()].into_iter();
        assert!(generated_attribute_paths(root, paths())
            .unwrap()
            .contains("example.js"));
        assert!(!generated_attribute_paths_at(root, &head, paths(), true)
            .unwrap()
            .contains("example.js"));
    }

    #[test]
    fn pull_request_review_rejects_shallow_history_without_mutation() {
        let dir = repository();
        let root = dir.path();
        let base = current_head_commit(root).unwrap();
        let shallow = format!("{base}\n");
        fs::write(root.join(".git/shallow"), &shallow).unwrap();
        let error =
            review_pull_request("repo", "Repo", root, 1, &base, &base, &[], &[]).unwrap_err();
        assert!(error.contains("shallow"));
        assert_eq!(
            fs::read_to_string(root.join(".git/shallow")).unwrap(),
            shallow
        );
    }

    #[test]
    fn generated_attribute_uses_analyzed_head_and_honors_negation() {
        let dir = repository();
        fs::write(
            dir.path().join(".gitattributes"),
            "*.js linguist-generated\nsrc/*.js -linguist-generated\n",
        )
        .unwrap();
        fs::write(dir.path().join("generated.js"), "one\n").unwrap();
        fs::create_dir_all(dir.path().join("src")).unwrap();
        fs::write(dir.path().join("src/ordinary.js"), "one\n").unwrap();
        run(dir.path(), &["add", "."]);
        run(dir.path(), &["commit", "-qm", "attributes"]);
        fs::write(
            dir.path().join(".gitattributes"),
            "*.js -linguist-generated\n",
        )
        .unwrap();
        let generated = generated_attribute_paths(
            dir.path(),
            ["generated.js".to_owned(), "src/ordinary.js".to_owned()].into_iter(),
        )
        .unwrap();
        assert_eq!(generated, ["generated.js".to_owned()].into_iter().collect());
    }

    #[test]
    fn generated_attribute_handles_input_and_output_larger_than_pipes() {
        const CHILD_ENV: &str = "PROJECT_MGR_ATTRIBUTE_PIPE_TEST_CHILD";
        if std::env::var_os(CHILD_ENV).is_some() {
            let dir = repository();
            fs::write(
                dir.path().join(".gitattributes"),
                "*.js linguist-generated\n",
            )
            .unwrap();
            run(dir.path(), &["add", ".gitattributes"]);
            run(dir.path(), &["commit", "-qm", "attributes"]);
            let paths = (0..10_000)
                .map(|index| format!("generated/file-{index:05}-with-spaces.js"))
                .collect::<Vec<_>>();
            let actual = generated_attribute_paths(dir.path(), paths.iter().cloned()).unwrap();
            assert_eq!(actual, paths.into_iter().collect());
            return;
        }

        // Bound a regression in which Git and the caller both block on full pipes.
        let mut child = Command::new(std::env::current_exe().unwrap())
            .args([
                "--exact",
                "change_review::tests::generated_attribute_handles_input_and_output_larger_than_pipes",
            ])
            .env(CHILD_ENV, "1")
            .stdout(Stdio::null())
            .stderr(Stdio::null())
            .spawn()
            .unwrap();
        let deadline = std::time::Instant::now() + std::time::Duration::from_secs(15);
        loop {
            if let Some(status) = child.try_wait().unwrap() {
                assert!(status.success(), "attribute pipe test failed: {status}");
                break;
            }
            if std::time::Instant::now() >= deadline {
                let _ = child.kill();
                let _ = child.wait();
                panic!("attribute pipe test timed out");
            }
            std::thread::sleep(std::time::Duration::from_millis(20));
        }
    }

    #[test]
    fn viewed_files_persist_per_ticket_and_are_cleared_when_head_changes() {
        let store = ManagementStore::in_memory().unwrap();
        let first = store
            .set_change_review_file_viewed(
                "workspace-1",
                "ticket-a.md",
                "repo-1",
                "head-1",
                "src/a.rs",
                true,
            )
            .unwrap();
        assert_eq!(first, vec!["src/a.rs"]);

        let same_head = store
            .sync_change_review_state("workspace-1", "ticket-a.md", "repo-1", "head-1")
            .unwrap();
        assert_eq!(same_head, vec!["src/a.rs"]);

        let another_ticket = store
            .sync_change_review_state("workspace-1", "ticket-b.md", "repo-1", "head-1")
            .unwrap();
        assert!(another_ticket.is_empty());
        let another_repository = store
            .sync_change_review_state("workspace-1", "ticket-a.md", "repo-2", "head-1")
            .unwrap();
        assert!(another_repository.is_empty());

        let new_head = store
            .sync_change_review_state("workspace-1", "ticket-a.md", "repo-1", "head-2")
            .unwrap();
        assert!(new_head.is_empty());
    }

    #[test]
    fn viewed_file_can_be_unchecked_without_affecting_other_paths() {
        let store = ManagementStore::in_memory().unwrap();
        for file in ["src/a.rs", "src/b.rs"] {
            store
                .set_change_review_file_viewed(
                    "workspace-1",
                    "ticket-a.md",
                    "repo-1",
                    "head-1",
                    file,
                    true,
                )
                .unwrap();
        }
        let remaining = store
            .set_change_review_file_viewed(
                "workspace-1",
                "ticket-a.md",
                "repo-1",
                "head-1",
                "src/a.rs",
                false,
            )
            .unwrap();
        assert_eq!(remaining, vec!["src/b.rs"]);
    }

    #[test]
    fn repository_view_state_marks_files_and_resets_on_a_new_commit() {
        let dir = repository();
        run(dir.path(), &["checkout", "-qb", "ticket"]);
        fs::write(dir.path().join("tracked.txt"), "ticket change\n").unwrap();
        run(dir.path(), &["commit", "-qam", "ticket change"]);
        let store = ManagementStore::in_memory().unwrap();

        let first = load_for_ticket_repository_path(
            &store,
            "workspace-1",
            "ticket-a.md",
            "repo-1",
            dir.path(),
        )
        .unwrap();
        assert!(!first[0].files[0].viewed);
        store
            .set_change_review_file_viewed(
                "workspace-1",
                "ticket-a.md",
                "repo-1",
                &current_head_commit(dir.path()).unwrap(),
                "tracked.txt",
                true,
            )
            .unwrap();
        let viewed = load_for_ticket_repository_path(
            &store,
            "workspace-1",
            "ticket-a.md",
            "repo-1",
            dir.path(),
        )
        .unwrap();
        assert!(viewed[0].files[0].viewed);

        fs::write(dir.path().join("tracked.txt"), "local edit\n").unwrap();
        let local_edit = load_for_ticket_repository_path(
            &store,
            "workspace-1",
            "ticket-a.md",
            "repo-1",
            dir.path(),
        )
        .unwrap();
        assert!(
            local_edit[0]
                .files
                .iter()
                .find(|file| file.change_source == "branch")
                .unwrap()
                .viewed
        );

        run(dir.path(), &["add", "tracked.txt"]);
        run(dir.path(), &["commit", "-qm", "new revision"]);
        let new_commit = load_for_ticket_repository_path(
            &store,
            "workspace-1",
            "ticket-a.md",
            "repo-1",
            dir.path(),
        )
        .unwrap();
        assert!(new_commit[0].files.iter().all(|file| !file.viewed));
    }

    #[test]
    fn review_includes_tracked_and_untracked_working_tree_files() {
        let dir = repository();
        fs::write(dir.path().join("tracked.txt"), "updated\n").unwrap();
        fs::write(dir.path().join("new file.txt"), "added\n").unwrap();
        let review = review_repository("repo", "Example", dir.path());
        assert_eq!(review.files.len(), 2);
        let tracked = review
            .files
            .iter()
            .find(|file| file.path == "tracked.txt" && file.change_source == "workingTree")
            .unwrap();
        assert!(tracked.diff.as_deref().unwrap().contains("+updated"));
        let untracked = review
            .files
            .iter()
            .find(|file| file.path == "new file.txt")
            .unwrap();
        assert_eq!(untracked.status, "untracked");
        assert!(untracked.diff.as_deref().unwrap().contains("+added"));
    }

    #[test]
    fn review_separates_merge_base_branch_changes_from_local_changes() {
        let dir = repository();
        run(dir.path(), &["checkout", "-qb", "topic"]);
        fs::write(dir.path().join("tracked.txt"), "branch version\n").unwrap();
        run(dir.path(), &["commit", "-qam", "topic change"]);
        run(
            dir.path(),
            &["checkout", "-qb", "upstream-progress", "main"],
        );
        fs::write(dir.path().join("upstream-only.txt"), "base progressed\n").unwrap();
        run(dir.path(), &["add", "upstream-only.txt"]);
        run(dir.path(), &["commit", "-qm", "advance base"]);
        run(
            dir.path(),
            &["update-ref", "refs/remotes/origin/main", "HEAD"],
        );
        run(dir.path(), &["checkout", "-q", "topic"]);

        fs::write(dir.path().join("tracked.txt"), "local version\n").unwrap();
        fs::write(dir.path().join("untracked.txt"), "local new file\n").unwrap();

        let review = review_repository("repo", "Example", dir.path());
        let branch_file = review
            .files
            .iter()
            .find(|file| file.path == "tracked.txt" && file.change_source == "branch")
            .unwrap();
        let local_file = review
            .files
            .iter()
            .find(|file| file.path == "tracked.txt" && file.change_source == "workingTree")
            .unwrap();
        let untracked_file = review
            .files
            .iter()
            .find(|file| file.path == "untracked.txt")
            .unwrap();

        assert!(branch_file
            .diff
            .as_deref()
            .unwrap()
            .contains("+branch version"));
        assert!(local_file
            .diff
            .as_deref()
            .unwrap()
            .contains("+local version"));
        assert_eq!(untracked_file.change_source, "workingTree");
        assert!(review
            .files
            .iter()
            .all(|file| file.path != "upstream-only.txt"));
        assert_eq!(review.comparison_target.as_deref(), Some("origin/main"));
    }

    #[test]
    fn review_excludes_untracked_files_ignored_by_gitignore() {
        let dir = repository();
        fs::write(dir.path().join(".gitignore"), "ignored.tmp\n").unwrap();
        fs::write(dir.path().join("ignored.tmp"), "ignored\n").unwrap();
        let review = review_repository("repo", "Example", dir.path());
        assert!(
            review.files.iter().all(|file| file.path != "ignored.tmp"),
            "ignored untracked files must not appear in Change Review"
        );
    }

    #[test]
    fn review_reuses_repository_status_for_each_file() {
        let dir = repository();
        for index in 0..10 {
            fs::write(dir.path().join(format!("file-{index}.txt")), "base\n").unwrap();
        }
        run(dir.path(), &["add", "."]);
        run(dir.path(), &["commit", "-qm", "add files"]);
        for index in 0..10 {
            fs::write(dir.path().join(format!("file-{index}.txt")), "changed\n").unwrap();
        }
        GIT_INVOCATIONS.with(|count| count.set(0));
        let review = review_repository("repo", "Example", dir.path());
        let calls = GIT_INVOCATIONS.with(|count| count.get());
        assert_eq!(review.files.len(), 20);
        assert!(calls <= 30, "unexpected Git process count: {calls}");
    }

    #[test]
    fn missing_origin_and_local_refs_keeps_working_tree_status_visible() {
        let dir = repository();
        run(
            dir.path(),
            &["update-ref", "-d", "refs/remotes/origin/main"],
        );
        run(dir.path(), &["update-ref", "-d", "refs/heads/main"]);
        fs::write(dir.path().join("tracked.txt"), "edited\n").unwrap();
        fs::write(dir.path().join("new.txt"), "new\n").unwrap();
        let review = review_repository("repo", "Example", dir.path());
        assert!(review
            .comparison_error
            .as_deref()
            .unwrap()
            .contains("local main, or local master"));
        assert!(review.comparison_target.is_none());
        assert_eq!(review.files.len(), 2);
        assert!(review.files.iter().any(|file| {
            file.path == "tracked.txt" && file.change_source == "workingTree" && file.diff.is_none()
        }));
        assert!(review
            .files
            .iter()
            .any(|file| file.path == "new.txt" && file.diff.is_some()));
    }

    #[test]
    fn local_main_and_master_are_supported_fallbacks() {
        for branch in ["main", "master"] {
            let dir = repository();
            run(
                dir.path(),
                &["update-ref", "-d", "refs/remotes/origin/main"],
            );
            if branch == "master" {
                run(dir.path(), &["update-ref", "refs/heads/master", "HEAD"]);
                run(dir.path(), &["update-ref", "-d", "refs/heads/main"]);
                run(dir.path(), &["symbolic-ref", "HEAD", "refs/heads/master"]);
            }
            fs::write(dir.path().join("tracked.txt"), "edited\n").unwrap();
            let review = review_repository("repo", "Example", dir.path());
            let expected_target = format!("local {branch}");
            assert_eq!(
                review.comparison_target.as_deref(),
                Some(expected_target.as_str())
            );
            assert!(review.files[0].diff.as_deref().unwrap().contains("+edited"));
        }
    }

    #[test]
    fn origin_master_is_used_when_it_is_the_only_supported_default_ref() {
        let dir = repository();
        run(
            dir.path(),
            &["update-ref", "-d", "refs/remotes/origin/main"],
        );
        run(
            dir.path(),
            &["update-ref", "refs/remotes/origin/master", "HEAD"],
        );
        fs::write(dir.path().join("tracked.txt"), "updated\n").unwrap();
        let review = review_repository("repo", "Example", dir.path());
        assert_eq!(review.comparison_target.as_deref(), Some("origin/master"));
        assert!(review.files[0]
            .diff
            .as_deref()
            .unwrap()
            .contains("+updated"));
    }

    #[test]
    fn configured_origin_head_selects_master_when_both_names_exist() {
        let dir = repository();
        run(
            dir.path(),
            &["update-ref", "refs/remotes/origin/master", "HEAD"],
        );
        run(
            dir.path(),
            &[
                "symbolic-ref",
                "refs/remotes/origin/HEAD",
                "refs/remotes/origin/master",
            ],
        );
        let review = review_repository("repo", "Example", dir.path());
        assert_eq!(review.comparison_target.as_deref(), Some("origin/master"));
    }

    #[test]
    fn origin_main_is_preferred_when_both_refs_exist_without_default_symref() {
        let dir = repository();
        run(
            dir.path(),
            &["update-ref", "refs/remotes/origin/master", "HEAD"],
        );
        let review = review_repository("repo", "Example", dir.path());
        assert_eq!(review.comparison_target.as_deref(), Some("origin/main"));
    }

    #[test]
    fn untracked_binary_remains_listed_without_text_diff() {
        let dir = repository();
        fs::write(dir.path().join("image.bin"), [0, 1, 2]).unwrap();
        let review = review_repository("repo", "Example", dir.path());
        let file = review
            .files
            .iter()
            .find(|file| file.path == "image.bin")
            .unwrap();
        assert!(file.diff.is_none());
        assert!(file.diff_error.as_deref().unwrap().contains("Binary"));
    }

    #[cfg(unix)]
    #[test]
    fn untracked_symlinks_are_listed_without_reading_their_targets() {
        let dir = repository();
        let outside = tempfile::tempdir().unwrap();
        fs::write(outside.path().join("private.txt"), "outside contents").unwrap();
        std::os::unix::fs::symlink(
            outside.path().join("private.txt"),
            dir.path().join("linked.txt"),
        )
        .unwrap();

        let review = review_repository("repo", "Example", dir.path());
        let file = review
            .files
            .iter()
            .find(|file| file.path == "linked.txt")
            .unwrap();

        assert!(file.diff.is_none());
        assert!(file
            .diff_error
            .as_deref()
            .unwrap()
            .contains("Symbolic links"));
    }

    #[test]
    fn tracked_binary_remains_listed_without_rendering_git_binary_patch() {
        let dir = repository();
        fs::write(dir.path().join("image.bin"), [0, 1, 2]).unwrap();
        run(dir.path(), &["add", "image.bin"]);
        run(dir.path(), &["commit", "-qm", "add binary"]);
        run(
            dir.path(),
            &["update-ref", "refs/remotes/origin/main", "HEAD~1"],
        );
        let review = review_repository("repo", "Example", dir.path());
        let file = review
            .files
            .iter()
            .find(|file| file.path == "image.bin")
            .unwrap();
        assert!(file.diff.is_none());
        assert!(file.diff_error.as_deref().unwrap().contains("Binary"));
    }

    #[test]
    fn merge_conflicts_are_listed_with_conflicted_status() {
        let dir = repository();
        run(dir.path(), &["checkout", "-qb", "other"]);
        fs::write(dir.path().join("tracked.txt"), "other\n").unwrap();
        run(dir.path(), &["commit", "-qam", "other edit"]);
        run(dir.path(), &["checkout", "-q", "main"]);
        fs::write(dir.path().join("tracked.txt"), "local\n").unwrap();
        run(dir.path(), &["commit", "-qam", "local edit"]);
        let merge = Command::new("git")
            .arg("-C")
            .arg(dir.path())
            .args(["merge", "other"])
            .output()
            .unwrap();
        assert!(!merge.status.success());
        let review = review_repository("repo", "Example", dir.path());
        let file = review
            .files
            .iter()
            .find(|file| file.path == "tracked.txt" && file.change_source == "workingTree")
            .unwrap();
        assert_eq!(file.status, "conflicted");
    }

    #[test]
    fn rename_status_does_not_create_a_spurious_file_entry() {
        let dir = repository();
        run(dir.path(), &["mv", "tracked.txt", "renamed.txt"]);
        let review = review_repository("repo", "Example", dir.path());
        assert_eq!(review.files.len(), 1);
        assert_eq!(review.files[0].path, "renamed.txt");
        assert!(review.files[0].status.contains('R'));
    }

    #[test]
    fn command_response_uses_the_frontend_contract_field_names() {
        let repository = ReviewRepository {
            repository_id: "repo".into(),
            name: "Example".into(),
            path: "/repo".into(),
            comparison_target: Some("origin/master".into()),
            merge_base: Some("abc123".into()),
            comparison_error: None,
            files: vec![ReviewFile {
                layers: vec![ReviewLayer::OtherChanges],
                path: "file.txt".into(),
                status: "M".into(),
                change_source: "workingTree".into(),
                diff: Some("+line".into()),
                diff_error: None,
                viewed: false,
            }],
            path_overrides: vec![],
        };
        let value = serde_json::to_value(repository).unwrap();
        assert_eq!(value["repositoryId"], "repo");
        assert_eq!(value["comparisonError"], serde_json::Value::Null);
        assert_eq!(value["comparisonTarget"], "origin/master");
        assert_eq!(value["mergeBase"], "abc123");
        assert_eq!(value["files"][0]["changeSource"], "workingTree");
        assert_eq!(value["files"][0]["viewed"], false);
        assert_eq!(value["files"][0]["diffError"], serde_json::Value::Null);
        assert_eq!(value["pathOverrides"], serde_json::json!([]));
    }

    #[test]
    fn owner_lookup_uses_management_store_and_rejects_legacy_task_owners() {
        let root = tempfile::tempdir().unwrap();
        fs::create_dir_all(root.path().join("home")).unwrap();
        fs::create_dir_all(root.path().join("tmp")).unwrap();
        let store = ManagementStore::open_with_paths(
            root.path().join("management.sqlite"),
            root.path().join("home"),
            root.path().join("tmp"),
        )
        .unwrap();
        store
            .create_workspace(&NewWorkspace {
                id: "workspace-review".into(),
                name: "Review".into(),
                slug: "review".into(),
                description: None,
                kind: WorkspaceKind::Regular,
                created_at: 1,
            })
            .unwrap();
        assert!(load_for_owner(&store, "workspace", "workspace-review")
            .unwrap()
            .is_empty());
        assert!(load_for_owner(&store, "quick_request", "workspace-review").is_err());
        assert!(load_for_owner(&store, "task", "legacy-task").is_err());
        assert!(load_for_owner(&store, "workspace", "not-found").is_err());
    }
}
