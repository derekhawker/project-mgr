#[path = "../src/possible_definitions.rs"]
mod possible_definitions;

use possible_definitions::lookup;
use std::fs;

#[test]
fn finds_live_unchanged_and_untracked_definitions_without_git_objects() {
    let root = tempfile::tempdir().unwrap();
    fs::write(root.path().join("unchanged.rs"), "fn needle() {}\n").unwrap();
    fs::write(root.path().join("new.ts"), "const needle = () => 1;\n").unwrap();
    let first = lookup(root.path(), "needle").unwrap();
    assert_eq!(first.candidates.len(), 2);
    assert!(!first.incomplete);
    assert!(first
        .candidates
        .iter()
        .all(|c| c.label == "Possible definition" && c.name == "needle"));
    fs::write(root.path().join("unchanged.rs"), "\nfn edited() {}\n").unwrap();
    assert_eq!(lookup(root.path(), "needle").unwrap().candidates.len(), 1);
    let changed = lookup(root.path(), "edited").unwrap();
    assert_eq!(changed.candidates[0].path, "unchanged.rs");
    assert_eq!(changed.candidates[0].line, 2);
    assert_eq!(changed.candidates[0].column, 4);
}

#[test]
fn syntax_ignores_calls_comments_and_strings_and_retains_ambiguous_candidates() {
    let root = tempfile::tempdir().unwrap();
    fs::write(
        root.path().join("sample.js"),
        r#"
// function needle() {}
const text = "function needle() {}";
needle();
function needle() {}
class Example { needle() {} }
const needle = () => 42;
"#,
    )
    .unwrap();
    let result = lookup(root.path(), "needle").unwrap();
    assert_eq!(result.candidates.len(), 3, "{result:?}");
    assert!(!result.incomplete);
}

#[test]
fn supports_python_go_typescript_tsx_and_rust_methods() {
    let root = tempfile::tempdir().unwrap();
    for (path, source) in [
        (
            "a.py",
            "class Example:\n    def needle(self):\n        pass\n",
        ),
        ("b.go", "package main\nfunc (s Sample) needle() {}\n"),
        ("c.ts", "class Example { needle(): void {} }\n"),
        ("d.tsx", "const needle = () => <div />;\n"),
        (
            "e.rs",
            "struct Example; impl Example { fn needle(&self) {} }\n",
        ),
    ] {
        fs::write(root.path().join(path), source).unwrap();
    }
    let result = lookup(root.path(), "needle").unwrap();
    assert_eq!(result.candidates.len(), 5, "{result:?}");
    assert!(!result.incomplete);
}

#[test]
fn rejects_non_identifiers_and_prunes_dependency_and_git_directories() {
    let root = tempfile::tempdir().unwrap();
    for bad in ["", "../escape", "one.two", "a();", "1name"] {
        assert!(lookup(root.path(), bad).is_err());
    }
    for dir in [".git", "node_modules", "target"] {
        fs::create_dir(root.path().join(dir)).unwrap();
        fs::write(root.path().join(dir).join("fake.rs"), "fn needle() {}").unwrap();
    }
    assert!(lookup(root.path(), "needle").unwrap().candidates.is_empty());
}

#[test]
fn bounds_file_size_and_candidate_count_and_reports_partial_scan() {
    let root = tempfile::tempdir().unwrap();
    fs::write(root.path().join("huge.rs"), " ".repeat(512 * 1024 + 1)).unwrap();
    assert!(lookup(root.path(), "needle").unwrap().incomplete);
    fs::remove_file(root.path().join("huge.rs")).unwrap();
    fs::write(root.path().join("many.rs"), "fn needle() {}\n".repeat(101)).unwrap();
    let result = lookup(root.path(), "needle").unwrap();
    assert_eq!(result.candidates.len(), 100);
    assert!(result.incomplete);
}

#[test]
fn malformed_source_is_reported_as_incomplete_not_resolved() {
    let root = tempfile::tempdir().unwrap();
    fs::write(root.path().join("broken.rs"), "fn needle( {\n").unwrap();
    let result = lookup(root.path(), "needle").unwrap();
    assert!(result.incomplete);
    assert!(result.candidates.is_empty());
}

#[test]
fn directory_depth_is_bounded() {
    let root = tempfile::tempdir().unwrap();
    let mut nested = root.path().to_path_buf();
    for _ in 0..50 {
        nested.push("nested");
        fs::create_dir(&nested).unwrap();
    }
    fs::write(nested.join("deep.rs"), "fn needle() {}\n").unwrap();
    let result = lookup(root.path(), "needle").unwrap();
    assert!(result.incomplete);
    assert!(result.candidates.is_empty());
}

#[cfg(unix)]
#[test]
fn skips_file_and_directory_symlinks_and_special_files() {
    use std::os::unix::fs::symlink;
    let root = tempfile::tempdir().unwrap();
    let outside = tempfile::tempdir().unwrap();
    fs::write(outside.path().join("escape.rs"), "fn needle() {}").unwrap();
    symlink(
        outside.path().join("escape.rs"),
        root.path().join("file.rs"),
    )
    .unwrap();
    symlink(outside.path(), root.path().join("directory")).unwrap();
    let fifo = root.path().join("pipe.rs");
    let fifo_name = std::ffi::CString::new(fifo.as_os_str().as_encoded_bytes()).unwrap();
    assert_eq!(unsafe { libc::mkfifo(fifo_name.as_ptr(), 0o600) }, 0);
    assert!(lookup(root.path(), "needle").unwrap().candidates.is_empty());
}
