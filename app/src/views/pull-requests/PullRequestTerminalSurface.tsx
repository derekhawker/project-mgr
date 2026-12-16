import { For, Show } from "solid-js";
import { Button, Tab, TabList } from "@ui-lib";

/** App-lifetime terminal hosts; changing tabs never detaches or stops a process. */
export function PullRequestTerminalSurface(props) {
  return (
    <section class="terminal-card" aria-label="Pull request terminals" hidden={!props.active()}>
      <div class="terminal-toolbar">
        <Button onClick={props.onBack}>Back to review</Button>
        <TabList label="Pull request terminals" value={props.selected()} onChange={props.onSelect}>
          <For each={props.terminals()}>{(terminal) => (
            <Tab value={terminal.id} controls={`pr-panel-${terminal.id}`} onClose={() => void props.onClose(terminal.id)} closeLabel={`Close ${terminal.kind === "tool" ? "tool" : "OpenCode"} terminal`}>
              {terminal.label || (terminal.kind === "tool" ? "PR tool" : "OpenCode explanation")}
            </Tab>
          )}</For>
        </TabList>
      </div>
      <For each={props.allTerminals?.() ?? props.terminals()}>{(terminal) => (
        <div id={`pr-panel-${terminal.id}`} role="tabpanel" aria-label={terminal.label || "Pull request terminal"} hidden={!props.terminals().some((item) => item.id === terminal.id) || props.selected() !== terminal.id}>
          <Show when={terminal.attachError}><p role="alert">Could not attach terminal: {terminal.attachError} <Button onClick={() => props.onRetry?.(terminal.id)}>Retry attachment</Button></p></Show>
          <div id={`pr-terminal-${terminal.id}`} class="terminal-surface" />
        </div>
      )}</For>
    </section>
  );
}
