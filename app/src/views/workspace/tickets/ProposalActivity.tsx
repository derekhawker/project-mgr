import { createSignal, For, onCleanup, Show } from "solid-js";
import styles from "./ProposalActivity.module.css";

export function createProposalActivity() {
  const [items, setItems] = createSignal([]);
  let controller;
  const stop = () => {
    controller?.abort();
    controller = undefined;
    setItems([]);
  };
  onCleanup(stop);
  const start = () => {
    stop();
    controller = new AbortController();
    const signal = controller.signal;
    return {
      signal,
      onProgress: ({ callId, tool, status }) => {
        if (signal.aborted || typeof callId !== "string" || typeof tool !== "string" ||
            !/^[\w.-]+$/.test(tool) || /^(skill|read)$/i.test(tool) ||
            !["started", "completed", "failed"].includes(status)) return;
        setItems((previous) => {
          const index = previous.findIndex((item) => item.callId === callId);
          if (index >= 0) return previous.map((item, i) => i === index ? { ...item, status } : item);
          // A late completion for an evicted call must not displace a newer
          // activity item or resurrect the oldest row.
          if (status !== "started") return previous;
          return [...previous, { callId, tool, status }].slice(-4);
        });
      },
    };
  };
  return { items, start, stop };
}

export function ProposalActivity(props) {
  return (
    <Show when={props.active}>
      <div class={styles.activity} role="status" aria-label="Preparing tickets">
        <strong>Preparing tickets<span class={styles.dots} aria-hidden="true">...</span></strong>
        <ul class={styles.list}>
          <For each={props.items()}>{(item) => (
            <li><span>{item.tool}</span><span>{item.status === "started" ? "Running" : item.status === "completed" ? "Completed" : "Failed"}</span></li>
          )}</For>
        </ul>
      </div>
    </Show>
  );
}
