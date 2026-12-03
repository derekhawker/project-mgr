import assert from "node:assert/strict";
import test from "node:test";
import {
  repositoryNameFromGitUrl,
  workspaceTitleFromRepositoryName,
} from "../src/features/new-work/modal/workspaceTitle.ts";

test("repository names become editable word-spaced workspace title suggestions", () => {
  const cases = [
    ["my_repoName", "My Repo Name"],
    ["lower-case_name", "Lower Case Name"],
    ["XMLParser", "XML Parser"],
    [" already__spaced ", "Already Spaced"],
  ];
  for (const [repositoryName, expected] of cases) {
    assert.equal(workspaceTitleFromRepositoryName(repositoryName), expected);
  }
});

test("repository name suggestions work for HTTPS and SCP-style Git URLs", () => {
  assert.equal(
    repositoryNameFromGitUrl("https://github.com/org/my_repo.git"),
    "my_repo",
  );
  assert.equal(
    repositoryNameFromGitUrl("git@github.com:org/my-repo.git"),
    "my-repo",
  );
});
