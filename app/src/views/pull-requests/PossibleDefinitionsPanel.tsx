import { For, Show, createEffect, createSignal, onCleanup } from "solid-js";
import { Portal } from "solid-js/web";
import { Button, Input, Modal } from "@ui-lib";
import styles from "./PossibleDefinitionsPanel.module.css";

export type PossibleDefinition = {
  path: string;
  line: number;
  column: number;
  name: string;
  label: string;
};
export type PossibleDefinitionsPanelProps = {
  contextKey: string;
  /** New object for every double-click, including repeated identical names. */
  request?: () => { name: string } | null;
  onLookup: (name: string) => Promise<{ candidates: PossibleDefinition[]; incomplete: boolean }>;
  onReadSource: (candidate: PossibleDefinition) => Promise<{ path: string; content: string }>;
};

/** Presentation adapter. Both callbacks must use a backend-verified PR identity,
 * never a client-supplied checkout root. Source is read from that live worktree,
 * not from the diff or Git blobs. Changing contextKey invalidates pending reads.
 */
export function PossibleDefinitionsPanel(props: PossibleDefinitionsPanelProps) {
  const [name, setName] = createSignal("");
  const [result, setResult] = createSignal(null);
  const [busy, setBusy] = createSignal(false);
  const [error, setError] = createSignal("");
  const [source, setSource] = createSignal(null);
  const [candidate, setCandidate] = createSignal(null);
  let generation = 0;
  let sourceGeneration = 0;
  createEffect(() => {
    void props.contextKey;
    generation++;
    sourceGeneration++;
    setName(""); setResult(null); setBusy(false); setError("");
    setSource(null); setCandidate(null);
  });
  createEffect(() => {
    const request = props.request?.();
    if (request) {
      setName(request.name);
      void lookup(request.name);
    }
  });
  onCleanup(() => { generation++; sourceGeneration++; });

  async function lookup(query) {
    const token = ++generation;
    sourceGeneration++;
    setBusy(true); setError(""); setSource(null); setCandidate(null);
    try {
      const next = await props.onLookup(query);
      if (token === generation) setResult(next);
    } catch (e) {
      if (token === generation) { setResult(null); setError(`Could not find possible definitions: ${String(e)}`); }
    } finally {
      if (token === generation) setBusy(false);
    }
  }
  async function openSource(next) {
    const token = ++sourceGeneration;
    setCandidate(next); setSource(null); setError("");
    try {
      const text = await props.onReadSource(next);
      if (token === sourceGeneration) setSource(text);
    } catch (e) {
      if (token === sourceGeneration) setError(`Could not read live worktree source: ${String(e)}`);
    }
  }
  function back() {
    sourceGeneration++;
    setCandidate(null); setSource(null); setError("");
  }
  return <section class={styles.panel} aria-label="Function navigation">
    <form class={styles.search} onSubmit={(event) => { event.preventDefault(); void lookup(name()); }}>
      <label>Function name <Input aria-label="Function name" value={name()} onInput={(event) => setName(event.currentTarget.value)} /></label>
      <Button type="submit" disabled={busy() || !name().trim()}>Find possible definitions</Button>
      <Show when={busy()}><span role="status">Searching live worktree…</span></Show>
    </form>
    <Show when={error() && !candidate()}><p role="alert">{error()}</p></Show>
    <Show when={result()}>{(lookupResult) => <div aria-busy={busy()}>
      <p>Possible definitions in the live worktree. Names are matched by syntax, not resolved references.</p>
      <Show when={lookupResult().incomplete}><p role="status">Search incomplete; other possible definitions may exist.</p></Show>
      <Show when={!lookupResult().candidates.length}><p role="status">No possible definitions found in supported source files.</p></Show>
      <ul class={styles.results} aria-label="Possible definitions"><For each={lookupResult().candidates}>{(item) =>
        <li><Button disabled={busy()} onClick={() => void openSource(item)}>Possible definition: {item.path}:{item.line}</Button></li>
      }</For></ul>
    </div>}</Show>
    <Portal><Modal open={() => Boolean(candidate())} title="Possible definition — live worktree source" onCloseRequest={back} footer={() => <Button onClick={back}>Back to diff</Button>}>
      <Show when={candidate()}>{(target) => <>
        <p>{target().path}:{target().line} · Live worktree source, which may differ from the pull request diff.</p>
        <Show when={error()}><p role="alert">{error()}</p></Show>
        <Show when={!source() && !error()}><p role="status">Reading live worktree source…</p></Show>
        <Show when={source()}>{(file) => <pre class={styles.source} tabindex="0" aria-label={`Live worktree source: ${file().path}`}><For each={file().content.split("\n")}>{(line, index) =>
          <span class={styles.line} aria-current={index() + 1 === target().line ? "location" : undefined} ref={(element) => {
            if (index() + 1 === target().line) queueMicrotask(() => { if (element.isConnected) element.scrollIntoView?.({ block: "center" }); });
          }}><span class={styles.lineNumber} aria-hidden="true">{index() + 1}</span>{line || " "}</span>
        }</For></pre>}</Show>
      </>}</Show>
    </Modal></Portal>
  </section>;
}
