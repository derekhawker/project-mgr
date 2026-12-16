import { test, expect, vi } from "vitest";
import { createComponent } from "solid-js";
import { render } from "solid-js/web";
import { PullRequestTools } from "../src/views/pull-requests/PullRequestTools.tsx";

test("opening PR tools does not install missing dependencies; install is explicit", () => {
  const onInstall = vi.fn();
  const host = document.createElement("div");
  document.body.append(host);
  const dispose = render(() => createComponent(PullRequestTools, {
    available: () => true, open: true, onToggle() {}, groups: () => [{
      name: "repo", npmInstallNeeded: true, packageScripts: ["test"], makeTargets: [],
    }],
    onInstall, onRun() {}, onHandoff: vi.fn(),
  }), host);
  try {
    expect(onInstall).not.toHaveBeenCalled();
    const install = [...host.querySelectorAll("button")].find((button) => button.textContent === "Run npm install");
    expect(install).toBeTruthy();
    install.click();
    expect(onInstall).toHaveBeenCalledOnce();
    expect(host.textContent).toContain("test · repository root");
  } finally { dispose(); host.remove(); }
});
