//! Bounded, syntax-only lookup in the LIVE checkout, not Git objects or a diff.
//!
//! These are possible definitions, never resolved references: imports, receiver
//! types, scopes, overloads and macros are not resolved. Run on a blocking worker.
//! Results reflect files read during this request, not an atomic snapshot.

use cap_std::fs::Dir;
use serde::Serialize;
use std::io::Read;
use std::path::Path;
use std::time::{Duration, Instant};
use tree_sitter::{Language, Node, ParseOptions, Parser};

const MAX_ENTRIES: usize = 10_000;
const MAX_FILE_BYTES: usize = 512 * 1024;
const MAX_TOTAL_BYTES: usize = 16 * 1024 * 1024;
const MAX_CANDIDATES: usize = 100;
const MAX_DEPTH: usize = 48;
const DEADLINE: Duration = Duration::from_secs(2);

#[derive(Clone, Debug, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct PossibleDefinition {
    pub path: String,
    pub line: usize,
    /// One-based UTF-8 byte column, matching Tree-sitter coordinates.
    pub column: usize,
    pub name: String,
    pub label: String,
}

#[derive(Clone, Debug, Default, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct DefinitionLookup {
    pub candidates: Vec<PossibleDefinition>,
    /// A resource limit, unreadable source, or parse error prevented a full scan
    /// of supported files. False does not imply semantic resolution or coverage
    /// of other languages, ignored directories, or unsupported definition forms.
    pub incomplete: bool,
}

/// Search supported source files for an exact, unqualified identifier.
///
/// This intentionally supports Rust, JavaScript/JSX, TypeScript/TSX, Python and
/// Go only. Unsupported file types are not searched. Dependency/build folders
/// are pruned; neither ignore rules nor changed-file lists limit the search.
/// Symlinks are skipped. Capability-relative opens also prevent a concurrent
/// symlink replacement from escaping the directory being scanned.
/// The deadline bounds parsing/traversal cooperatively, not stalled OS I/O.
pub fn lookup(root: &Path, name: &str) -> Result<DefinitionLookup, String> {
    if name.is_empty()
        || name.len() > 256
        || !name.chars().enumerate().all(|(index, ch)| {
            ch == '_' || ch == '$' || ch.is_alphabetic() || (index > 0 && ch.is_numeric())
        })
    {
        return Err("Select a single function name to find possible definitions.".into());
    }
    let dir = Dir::open_ambient_dir(root, cap_std::ambient_authority())
        .map_err(|_| "Could not open the live worktree.".to_owned())?;
    let mut scan = Scan {
        name,
        deadline: Instant::now() + DEADLINE,
        entries: 0,
        bytes: 0,
        result: DefinitionLookup::default(),
    };
    scan.walk(&dir, "", 0);
    scan.result
        .candidates
        .sort_by(|a, b| (&a.path, a.line, a.column).cmp(&(&b.path, b.line, b.column)));
    Ok(scan.result)
}

struct Scan<'a> {
    name: &'a str,
    deadline: Instant,
    entries: usize,
    bytes: usize,
    result: DefinitionLookup,
}

impl Scan<'_> {
    fn exhausted(&mut self) -> bool {
        let exhausted = self.entries >= MAX_ENTRIES
            || self.bytes >= MAX_TOTAL_BYTES
            || self.result.candidates.len() >= MAX_CANDIDATES
            || Instant::now() >= self.deadline;
        self.result.incomplete |= exhausted;
        exhausted
    }

    fn walk(&mut self, dir: &Dir, prefix: &str, depth: usize) {
        let Ok(entries) = dir.entries() else {
            self.result.incomplete = true;
            return;
        };
        for entry in entries {
            if self.exhausted() {
                break;
            }
            self.entries += 1;
            let Ok(entry) = entry else {
                self.result.incomplete = true;
                continue;
            };
            let filename = entry.file_name();
            let Some(filename_str) = filename.to_str() else {
                self.result.incomplete = true;
                continue;
            };
            let Ok(kind) = entry.file_type() else {
                self.result.incomplete = true;
                continue;
            };
            if kind.is_symlink() {
                continue;
            }
            let path = if prefix.is_empty() {
                filename_str.to_owned()
            } else {
                format!("{prefix}/{filename_str}")
            };
            if kind.is_dir() {
                if matches!(
                    filename_str,
                    ".git"
                        | "node_modules"
                        | "target"
                        | "dist"
                        | "build"
                        | ".venv"
                        | "venv"
                        | "__pycache__"
                ) {
                    continue;
                }
                if depth >= MAX_DEPTH {
                    self.result.incomplete = true;
                    continue;
                }
                match dir.open_dir(&filename) {
                    Ok(child) => self.walk(&child, &path, depth + 1),
                    Err(_) => self.result.incomplete = true,
                }
            } else if kind.is_file() {
                let Some(language) = language_for(Path::new(filename_str)) else {
                    continue;
                };
                let mut options = cap_std::fs::OpenOptions::new();
                options.read(true);
                // A file can be replaced with a FIFO between enumeration and
                // open. Do not wait on special files, then verify the opened fd.
                #[cfg(unix)]
                {
                    use cap_std::fs::OpenOptionsExt;
                    options.custom_flags(libc::O_NONBLOCK | libc::O_NOFOLLOW);
                }
                let Ok(file) = dir.open_with(&filename, &options) else {
                    self.result.incomplete = true;
                    continue;
                };
                let Ok(metadata) = file.metadata() else {
                    self.result.incomplete = true;
                    continue;
                };
                if !metadata.is_file() || metadata.len() > MAX_FILE_BYTES as u64 {
                    self.result.incomplete = true;
                    continue;
                }
                let remaining = MAX_TOTAL_BYTES.saturating_sub(self.bytes);
                let max_read = MAX_FILE_BYTES.min(remaining);
                let mut bytes = Vec::new();
                if file
                    .take((max_read + 1) as u64)
                    .read_to_end(&mut bytes)
                    .is_err()
                {
                    self.result.incomplete = true;
                    continue;
                }
                self.bytes += bytes.len();
                if bytes.len() > max_read {
                    self.result.incomplete = true;
                    continue;
                }
                let Ok(source) = std::str::from_utf8(&bytes) else {
                    self.result.incomplete = true;
                    continue;
                };
                self.parse(&path, source, language);
            }
        }
    }

    fn parse(&mut self, path: &str, source: &str, language: Language) {
        if self.exhausted() {
            return;
        }
        let mut parser = Parser::new();
        if parser.set_language(&language).is_err() {
            self.result.incomplete = true;
            return;
        }
        let deadline = self.deadline;
        let mut progress = |_: &tree_sitter::ParseState| Instant::now() >= deadline;
        let options = ParseOptions::new().progress_callback(&mut progress);
        let Some(tree) = parser.parse_with_options(
            &mut |offset, _| source.as_bytes().get(offset..).unwrap_or_default(),
            None,
            Some(options),
        ) else {
            self.result.incomplete = true;
            return;
        };
        self.result.incomplete |= tree.root_node().has_error();
        // Cursor traversal avoids recursion on adversarial deeply nested input.
        let mut cursor = tree.walk();
        loop {
            if self.exhausted() {
                return;
            }
            let node = cursor.node();
            if let Some(name) = definition_name(node) {
                if !node.has_error() && name.utf8_text(source.as_bytes()).ok() == Some(self.name) {
                    let point = name.start_position();
                    self.result.candidates.push(PossibleDefinition {
                        path: path.to_owned(),
                        line: point.row + 1,
                        column: point.column + 1,
                        name: self.name.to_owned(),
                        label: "Possible definition".into(),
                    });
                }
            }
            if cursor.goto_first_child() {
                continue;
            }
            loop {
                if cursor.goto_next_sibling() {
                    break;
                }
                if !cursor.goto_parent() {
                    return;
                }
            }
        }
    }
}

fn language_for(path: &Path) -> Option<Language> {
    Some(match path.extension()?.to_str()? {
        "rs" => tree_sitter_rust::LANGUAGE.into(),
        "js" | "jsx" | "mjs" | "cjs" => tree_sitter_javascript::LANGUAGE.into(),
        "ts" | "mts" | "cts" => tree_sitter_typescript::LANGUAGE_TYPESCRIPT.into(),
        "tsx" => tree_sitter_typescript::LANGUAGE_TSX.into(),
        "py" | "pyi" => tree_sitter_python::LANGUAGE.into(),
        "go" => tree_sitter_go::LANGUAGE.into(),
        _ => return None,
    })
}

fn definition_name(node: Node<'_>) -> Option<Node<'_>> {
    match node.kind() {
        "function_item"
        | "function_signature_item"
        | "function_declaration"
        | "generator_function_declaration"
        | "function_definition"
        | "function_expression"
        | "generator_function"
        | "method_definition"
        | "method_declaration"
        | "method_signature"
        | "function_signature" => node.child_by_field_name("name"),
        "variable_declarator" => {
            let value = node.child_by_field_name("value")?;
            if matches!(
                value.kind(),
                "arrow_function" | "function_expression" | "generator_function"
            ) {
                let name = node.child_by_field_name("name")?;
                (name.kind() == "identifier").then_some(name)
            } else {
                None
            }
        }
        _ => None,
    }
}
