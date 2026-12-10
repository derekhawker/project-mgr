import { createSignal, onCleanup, onMount, Show } from "solid-js";
import {
  Button,
  Checkbox,
  ErrorMessage,
  FilterableSelect,
  Input,
  Modal,
  TextArea,
} from "@ui-lib";
import { StepProgress } from "../../../components/StepProgress.tsx";
import styles from "./CreateTicketIdeaModal.module.css";
import { createProposalActivity, ProposalActivity } from "./ProposalActivity.tsx";

/** Captures intent, reviews generated content, then creates a draft ticket. */
export function CreateTicketIdeaModal(props) {
  const [open, setOpen] = createSignal(false);
  const [workspaceId, setWorkspaceId] = createSignal("");
  let sourceSessionId = null;
  const [incompleteFilename, setIncompleteFilename] = createSignal("");
  const [confirmAbandon, setConfirmAbandon] = createSignal(false);
  let saving = false;
  let generation = 0;
  const disabled = () =>
    typeof props.disabled === "function" ? props.disabled() : props.disabled;
  const openDialog = (sessionId = null) => {
    if (open()) return;
    if (props.sessionMode && (typeof sessionId !== "string" || !sessionId.trim())) return;
    generation++;
    sourceSessionId = sessionId;
    setWorkspaceId(props.workspaceId?.() ?? "");
    setOpen(true);
  };
  const closeDialog = () => {
    if (saving || incompleteFilename()) return;
    generation++;
    setOpen(false);
  };

  onMount(() => {
    if (!props.openEvent) return;
    const openFromEvent = (event) => { if (!disabled()) openDialog(props.sessionMode ? event.detail?.sessionId : null); };
    window.addEventListener(props.openEvent, openFromEvent);
    onCleanup(() => window.removeEventListener(props.openEvent, openFromEvent));
  });

  return (
    <>
      <Show when={!props.hideTrigger}><Button
        id={props.triggerId}
        type="button"
        variant="primary"
        disabled={Boolean(disabled())}
        onClick={() => openDialog()}
      >
        {props.triggerLabel ?? "Create ticket…"}
      </Button></Show>
      <Modal
        open={() => open()}
        title="Create a ticket"
        size="wide"
        onCloseRequest={closeDialog}
        renderContent={() => {
          // This render factory runs inside Modal's open-scoped Show owner. Its
          // workflow state is therefore discarded whenever the dialog closes.
          const contentGeneration = generation;
          const capturedSessionId = sourceSessionId;
          const isCurrent = () => open() && generation === contentGeneration;
          const [step, setStep] = createSignal(1);
          const [idea, setIdea] = createSignal("");
          const [title, setTitle] = createSignal("");
          const [body, setBody] = createSignal("");
          const [startWork, setStartWork] = createSignal(false);
          const [busy, setBusy] = createSignal(false);
          const [error, setError] = createSignal("");
          const activity = createProposalActivity();
          const currentWorkspaceId = () =>
            props.workspaceSelector ? workspaceId() : props.workspaceId?.();
          const workspaceAvailable = () =>
            !props.workspaceSelector || Boolean(currentWorkspaceId());

          async function propose(event) {
            event.preventDefault();
            if (!idea().trim() || (!props.sessionMode && !workspaceAvailable()) || busy()) return;
            setBusy(true);
            setError("");
            try {
              const workspace = currentWorkspaceId();
              const progress = activity.start();
              const result = props.sessionMode
                ? await props.onPropose(capturedSessionId, idea(), startWork(), progress.onProgress, progress.signal)
                : await props.onPropose(idea(), startWork(), workspace, progress.onProgress, progress.signal);
              if (!isCurrent()) return;
              const proposal = props.sessionMode ? result.proposal : result;
              if (props.sessionMode) {
                const available = (props.workspaceGroups?.() ?? []).some((group) => group.options.some((option) => option.value === result.workspaceId));
                setWorkspaceId(available ? result.workspaceId : "");
              }
              setTitle(proposal.title);
              setBody(proposal.body);
              setStep(2);
            } catch (cause) {
              if (isCurrent())
                setError(
                  `Could not prepare a ticket proposal: ${String(cause)}`,
                );
            } finally {
              activity.stop();
              if (isCurrent()) setBusy(false);
            }
          }

          async function create() {
            if (busy() || incompleteFilename() || !workspaceAvailable()) return;
            setBusy(true);
            saving = true;
            setError("");
            try {
              const workspace = currentWorkspaceId();
              const result = await props.onCreate(
                title(),
                body(),
                startWork(),
                ...(workspace ? [workspace] : []),
              );
              if (!isCurrent()) return;
              const createdTicket = {
                ...(workspace ? { ...result, workspaceId: workspace } : result),
                startWork: startWork() && !result.startBlocked,
              };
              saving = false;
              closeDialog();
              await props.onTicketCreated?.(createdTicket);
            } catch (cause) {
              if (cause?.incompleteFilename) setIncompleteFilename(cause.incompleteFilename);
              if (isCurrent())
                setError(
                  `Could not create the ticket. Your edits are still here. ${String(cause)}`,
                );
            } finally {
              saving = false;
              if (isCurrent()) setBusy(false);
            }
          }

          const footer = (
            <div class={styles.actions}>
              <Show when={step() === 1}>
                <label class={styles.startWorkOption}>
                  <Checkbox
                    checked={startWork()}
                    disabled={busy()}
                    onChange={(event) =>
                      setStartWork(event.currentTarget.checked)
                    }
                  />
                  <span>
                    <strong>Create and start work</strong>
                  </span>
                </label>
              </Show>
              <Show when={step() === 2}>
                <Button
                  type="button"
                  disabled={busy() || Boolean(incompleteFilename())}
                  onClick={() => {
                    setStep(1);
                    setError("");
                  }}
                >
                  Back
                </Button>
              </Show>
              <Button type="button" disabled={busy() || Boolean(incompleteFilename())} onClick={closeDialog}>
                Cancel
              </Button>
              <Show when={incompleteFilename()}>
                <Show when={confirmAbandon()} fallback={<Button type="button" onClick={() => setConfirmAbandon(true)}>Abandon proposal…</Button>}>
                  <Button type="button" onClick={() => setConfirmAbandon(false)}>Keep proposal</Button>
                  <Button type="button" onClick={() => { setIncompleteFilename(""); setConfirmAbandon(false); closeDialog(); }}>Confirm abandon</Button>
                </Show>
              </Show>
              <Show when={step() === 1}>
                <Button
                  type="submit"
                  form="ticket-idea-form"
                  variant="primary"
                  disabled={busy() || !idea().trim() || (!props.sessionMode && !workspaceAvailable())}
                >
                  {busy() ? "Preparing…" : "Generate proposal"}
                </Button>
              </Show>
              <Show when={step() === 2}>
                <Button
                  type="button"
                  variant="primary"
                  disabled={busy() || Boolean(incompleteFilename()) || !workspaceAvailable() || !title().trim() || !body().trim()}
                  onClick={create}
                >
                  {busy()
                    ? startWork()
                      ? "Starting work…"
                      : "Creating…"
                    : startWork()
                      ? "Create and start work"
                      : "Create ticket"}
                </Button>
              </Show>
            </div>
          );

          return {
            body: (
              <>
                <StepProgress
                  label="Ticket creation steps"
                  activeStep={step}
                  steps={[{ label: "Description" }, { label: "Review" }]}
                />
                <ErrorMessage message={error} />
                <Show when={incompleteFilename()}>
                  <p>Saving left an incomplete file: {incompleteFilename()}. Inspect and recover it before trying again. Abandoning the proposal will not remove any files.</p>
                  <Show when={confirmAbandon()}><p>Abandon this proposal? The incomplete file {incompleteFilename()} will remain.</p></Show>
                </Show>
                <Show when={step() === 1}>
                  <form
                    id="ticket-idea-form"
                    class={styles.form}
                    onSubmit={propose}
                  >
                    <ProposalActivity active={busy()} items={activity.items} />
                    <Show when={props.workspaceSelector && !props.sessionMode}>
                      <FilterableSelect
                        id="ticket-workspace-select"
                        label="Workspace"
                        required
                        searchLabel="Filter workspaces"
                        placeholder="Choose a Workspace"
                        autoFocus={props.workspaceSelector}
                        value={workspaceId()}
                        groups={props.workspaceGroups?.() ?? []}
                        onChange={setWorkspaceId}
                      />
                    </Show>
                    <label for="ticket-idea">
                      What would you like this ticket to capture?
                    </label>
                    <TextArea
                      id="ticket-idea"
                      rows="7"
                      required
                      autofocus={!props.workspaceSelector || props.sessionMode}
                      value={idea()}
                      disabled={busy()}
                      onInput={(event) => setIdea(event.currentTarget.value)}
                      placeholder="Describe the problem, idea, or question…"
                    />
                  </form>
                </Show>
                <Show when={step() === 2}>
                  <div class={styles.form}>
                    <Show when={props.sessionMode}>
                      <FilterableSelect
                        id="ticket-session-workspace-select"
                        label="Workspace"
                        required
                        searchLabel="Filter workspaces"
                        placeholder="Choose a Workspace"
                        value={workspaceId()}
                        groups={props.workspaceGroups?.() ?? []}
                        onChange={setWorkspaceId}
                        disabled={busy() || Boolean(incompleteFilename())}
                      />
                    </Show>
                    <label for="ticket-title">Title</label>
                    <Input
                      id="ticket-title"
                      required
                      value={title()}
                      disabled={busy()}
                      onInput={(event) => setTitle(event.currentTarget.value)}
                    />
                    <label for="ticket-status">Status</label>
                    <Input id="ticket-status" value="draft" readonly />
                    <label for="ticket-body">Markdown body</label>
                    <TextArea
                      id="ticket-body"
                      rows="15"
                      required
                      value={body()}
                      disabled={busy()}
                      onInput={(event) => setBody(event.currentTarget.value)}
                    />
                    <p class={styles.note}>
                      The status is managed by the app. Your title and Markdown
                      body are editable.
                    </p>
                  </div>
                </Show>
              </>
            ),
            footer,
          };
        }}
      />
    </>
  );
}
