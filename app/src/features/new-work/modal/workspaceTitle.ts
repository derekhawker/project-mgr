export function workspaceTitleFromRepositoryName(name) {
  return String(name ?? "")
    .replace(/([A-Z]+)([A-Z][a-z])/g, "$1 $2")
    .replace(/([a-z0-9])([A-Z])/g, "$1 $2")
    .split(/[-_\s]+/)
    .filter(Boolean)
    .map((word) => word[0].toLocaleUpperCase() + word.slice(1))
    .join(" ");
}

export function repositoryNameFromGitUrl(url) {
  const value = String(url ?? "").trim().split(/[?#]/, 1)[0];
  const path = value.includes("://")
    ? value.slice(value.indexOf("://") + 3).split("/").slice(1).join("/")
    : value.includes(":")
      ? value.slice(value.indexOf(":") + 1)
      : value;
  const name = path.split("/").filter(Boolean).at(-1) ?? "";
  return name.endsWith(".git") ? name.slice(0, -4) : name;
}
