import { readFile, readdir } from "node:fs/promises";
import { isAbsolute, relative, resolve, sep } from "node:path";

const RULE_EXTENSIONS = new Set([".md", ".mdc"]);

function yamlPatterns(value) {
  if (Array.isArray(value)) return value.filter((item) => typeof item === "string").map((item) => item.trim()).filter(Boolean);
  if (typeof value === "string") {
    const text = value.trim();
    if (text.startsWith("[") && text.endsWith("]")) {
      const values = [];
      let quote;
      let start = 1;
      for (let i = 0; i < text.length - 1; i++) {
        if ((text[i] === "'" || text[i] === '"') && text[i - 1] !== "\\") quote = quote === text[i] ? undefined : quote ?? text[i];
        else if (text[i] === "," && !quote) { values.push(text.slice(start, i)); start = i + 1; }
      }
      values.push(text.slice(start, -1));
      return values.map(unquote).filter(Boolean);
    }
    return text ? [unquote(text)] : [];
  }
  return [];
}

function unquote(value) {
  const text = value.trim();
  if ((text.startsWith("'") && text.endsWith("'")) || (text.startsWith('"') && text.endsWith('"'))) return text.slice(1, -1);
  return text;
}

export function parseRule(source, filePath) {
  const match = /^---\s*\r?\n([\s\S]*?)\r?\n---(?:\r?\n|$)/.exec(source);
  let patterns = [];
  if (match) {
    let field;
    for (const line of match[1].split(/\r?\n/)) {
      const key = /^(paths|globs):\s*(.*)$/.exec(line);
      if (key) {
        field = key[1];
        patterns.push(...yamlPatterns(key[2]));
      } else if (field && /^\s+-\s*(.*?)\s*$/.test(line)) {
        patterns.push(unquote(line.replace(/^\s+-\s*/, "")));
      } else if (!/^\s/.test(line)) {
        field = undefined;
      }
    }
  }
  const content = match ? source.slice(match[0].length) : source;
  return { filePath, patterns: [...new Set(patterns)], content: content.trim(), globallyApplicable: patterns.length === 0 };
}

async function walk(directory) {
  let entries;
  try { entries = await readdir(directory, { withFileTypes: true }); }
  catch (error) {
    if (error.code === "ENOENT" || error.code === "ENOTDIR") return [];
    throw error;
  }
  const files = [];
  for (const entry of entries.sort((a, b) => a.name.localeCompare(b.name))) {
    if (entry.name.startsWith(".")) continue;
    const path = resolve(directory, entry.name);
    if (entry.isDirectory()) files.push(...await walk(path));
    else if (entry.isFile() && RULE_EXTENSIONS.has(entry.name.slice(entry.name.lastIndexOf(".")).toLowerCase())) files.push(path);
  }
  return files;
}

export async function discoverRules(projectDirectory) {
  const root = resolve(projectDirectory, ".agents", "rules");
  const files = await walk(root);
  const rules = [];
  for (const filePath of files) rules.push(parseRule(await readFile(filePath, "utf8"), filePath));
  return rules;
}

function globRegex(glob) {
  let result = "^";
  for (let i = 0; i < glob.length; i++) {
    const char = glob[i];
    if (char === "*") {
      if (glob[i + 1] === "*") {
        i++;
        if (glob[i + 1] === "/") { i++; result += "(?:.*/)?"; }
        else result += ".*";
      } else result += "[^/]*";
    } else if (char === "?") result += "[^/]";
    else if (char === "{") result += "(?:";
    else if (char === "}") result += ")";
    else if (char === ",") result += "|";
    else result += /[|\\{}()[\]^$+?.]/.test(char) ? `\\${char}` : char;
  }
  return new RegExp(`${result}$`);
}

export function matchesPath(rule, observedPath, projectDirectory) {
  if (rule.globPatterns === undefined) {
    rule.globPatterns = rule.patterns.map((pattern) => {
      const normalized = pattern.replaceAll("\\", "/").replace(/^\.\//, "");
      try { return globRegex(normalized); } catch { return null; }
    });
  }
  const absolutePath = isAbsolute(observedPath) ? resolve(observedPath) : resolve(projectDirectory, observedPath);
  const relativePath = relative(projectDirectory, absolutePath).split(sep).join("/");
  if (relativePath === ".." || relativePath.startsWith("../") || isAbsolute(relativePath)) return false;
  return rule.globPatterns.some((pattern) => pattern?.test(relativePath));
}

function pathFrom(input) {
  return typeof input?.filePath === "string" ? input.filePath : typeof input?.path === "string" ? input.path : undefined;
}

export function observedFilePaths({ tool, input, status, result }) {
  if (status !== "completed") return [];
  if (!["read", "write", "edit", "apply_patch", "lsp"].includes(tool)) return [];
  if (tool === "apply_patch" && typeof input?.patchText === "string") {
    return [...input.patchText.matchAll(/^\*\*\* (?:Add|Update|Delete) File: (.+)$/gm)].map((item) => item[1].trim());
  }
  const path = pathFrom(input);
  return path ? [path] : [];
}
