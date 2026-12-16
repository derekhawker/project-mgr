import {
  ActionMenu,
  ActionMenuGroup,
  ActionMenuItem,
  ActionMenuSeparator,
} from "@ui-lib";
import { For, Show, createSignal } from "solid-js";
import styles from "../workspace/repository-tools/RepositoryToolsMenu.module.css";

const handoffActions = [
  ["shell", "Open terminal"],
  ["external_terminal", "Open in external terminal"],
  ["idea", "Open in IntelliJ"],
  ["folder", "Show in folder"],
];

/** PR-specific adapter surface for the repository-tools menu. */
export function PullRequestTools(props) {
  const [status, setStatus] = createSignal("");
  const [statusHidden, setStatusHidden] = createSignal(true);
  const [busy, setBusy] = createSignal(false);

  async function handoff(action) {
    setBusy(true);
    setStatusHidden(false);
    setStatus(action === "shell" ? "Starting terminal…" : "Opening…");
    try {
      await props.onHandoff(action);
      setStatus("Opened successfully.");
    } catch (error) {
      setStatus(`Could not open: ${String(error)}`);
    } finally {
      setBusy(false);
    }
  }

  return (
    <ActionMenu
      class={`${styles.menu} ${props.class ?? ""}`}
      label="PR tools"
      triggerId={props.triggerId ?? "show-pr-tools"}
      contentId={props.contentId ?? "pr-tools-menu"}
      contentClass={styles.content}
      actionsLabel="Pull request tools"
      disabled={props.disabled?.() ?? false}
      hidden={!props.available()}
      open={props.open}
      onOpenChange={props.onToggle}
    >
      <ActionMenuGroup label="Open in…">
        <For each={handoffActions}>
          {([action, label]) => (
            <ActionMenuItem type="button" disabled={busy()} onClick={() => void handoff(action)}>
              {label}
            </ActionMenuItem>
          )}
        </For>
        <p class={styles.handoffStatus} role="status" hidden={statusHidden()}>{status()}</p>
        <Show when={props.error?.()}>
          <p class={styles.handoffStatus} role="status">{props.error()}</p>
        </Show>
      </ActionMenuGroup>
      <Show when={props.groups().length > 0}>
        <ActionMenuSeparator />
        <div class={styles.repositories}>
          <For each={props.groups()}>
            {(repository) => (
              <ActionMenuGroup label={repository.name} class={styles.group}>
                <Show when={repository.npmInstallNeeded}>
                  <ActionMenuItem type="button" disabled={busy()} onClick={() => props.onInstall(repository)}>
                    Run npm install
                  </ActionMenuItem>
                </Show>
                <For each={[
                  ["npm_script", repository.packageScriptEntries ?? (repository.packageScripts ?? []).map((name) => ({ name, directory: "" }))],
                  ["make_target", repository.makeTargetEntries ?? (repository.makeTargets ?? []).map((name) => ({ name, directory: "" }))],
                ]}>
                  {([kind, entries]) => (
                    <Show when={entries.length > 0}>
                      <ActionMenuGroup label={kind === "npm_script" ? "package.json" : "Makefile"} headingLevel={3}>
                        <For each={entries}>
                          {(entry) => (
                            <ActionMenuItem type="button" disabled={busy()} onClick={() => props.onRun(repository, kind, entry.name, entry.directory)}>
                              {entry.directory ? `${entry.name} · ${entry.directory}/` : `${entry.name} · repository root`}
                            </ActionMenuItem>
                          )}
                        </For>
                      </ActionMenuGroup>
                    </Show>
                  )}
                </For>
              </ActionMenuGroup>
            )}
          </For>
        </div>
      </Show>
    </ActionMenu>
  );
}
