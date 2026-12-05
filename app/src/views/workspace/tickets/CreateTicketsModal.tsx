import { createSignal, Index, onCleanup, onMount, Show } from "solid-js";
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
import reviewStyles from "./CreateTicketsModal.module.css";
import { createProposalActivity, ProposalActivity } from "./ProposalActivity.tsx";
import { WorkspaceTicketContent } from "./WorkspaceTicketContent.tsx";

// The batch result identifies saved items even when a later save fails. Never
// submit those items again: only the remaining, unsaved entries stay editable.
export function CreateTicketsModal(props) {
  const [open, setOpen] = createSignal(false);
  const [workspaceId, setWorkspaceId] = createSignal("");
  const [fixedWorkspace, setFixedWorkspace] = createSignal(false);
  const [idea, setIdea] = createSignal("");
  const [tickets, setTickets] = createSignal([]);
  const [step, setStep] = createSignal(1);
  const [selected, setSelected] = createSignal("draft:0");
  const [busy, setBusy] = createSignal(false);
  const [error, setError] = createSignal("");
  const [saved, setSaved] = createSignal([]);
  const [incompleteFilename, setIncompleteFilename] = createSignal("");
  const [recovering, setRecovering] = createSignal(false);
  const [confirmAbandon, setConfirmAbandon] = createSignal(false);
  let pending = false;
  const reset = () => {
    setIdea(""); setTickets([]); setStep(1); setSelected("draft:0"); setError(""); setSaved([]); setIncompleteFilename(""); setRecovering(false); setConfirmAbandon(false);
  };
  const openDialog = (event) => {
    if (open()) return;
    if (!saved().length && !incompleteFilename() && !recovering()) {
      const id = event?.detail?.workspaceId ?? props.workspaceId?.() ?? "";
      setWorkspaceId(id);
      setFixedWorkspace(Boolean(id));
    }
    setOpen(true);
  };
  const close = () => {
    if (pending || incompleteFilename()) return;
    setConfirmAbandon(false);
    setOpen(false);
    if (saved().length && !tickets().length) {
      const created = saved().map(({ ticket }) => ticket);
      Promise.resolve(props.onTicketsCreated?.(created, workspaceId())).catch(() => {});
      reset();
    } else if (!saved().length && !incompleteFilename() && !recovering()) reset();
  };
  onMount(() => {
    if (props.openEvent) window.addEventListener(props.openEvent, openDialog);
  });
  onCleanup(() => {
    if (props.openEvent)
      window.removeEventListener(props.openEvent, openDialog);
  });
  return (
    <>
      <Show when={!props.hideTrigger}>
        <Button
          type="button"
          onClick={openDialog}
        >
          {props.triggerLabel ?? "Create multiple tickets…"}
        </Button>
      </Show>
      <Modal
        open={open}
        title="Create multiple tickets"
        size="wide"
        onCloseRequest={close}
        renderContent={() => {
          const workspace = () => workspaceId();
          const activity = createProposalActivity();
          const update = (index, changes) =>
            setTickets((items) =>
              items.map((item, i) =>
                i === index ? { ...item, ...changes } : item,
              ),
            );
          async function propose(event) {
            event.preventDefault();
            if (busy() || props.disabled?.() || !workspace() || !idea().trim()) return;
            setBusy(true);
            pending = true;
            setError("");
            try {
              const progress = activity.start();
              const result = await props.onProposeBatch(idea(), workspace(), progress.onProgress, progress.signal);
              if (result.status === "insufficient_information") {
                setError(`More information is needed: ${result.reason}`);
                return;
              }
              const proposals = Array.isArray(result) ? result : result.tickets;
              if (!Array.isArray(proposals) || !proposals.length)
                throw new Error("Invalid proposal response.");
              setTickets(
                proposals.map((ticket) => ({
                  ...ticket,
                  startInvestigation: false,
                })),
              );
              setSelected("draft:0");
              setStep(2);
            } catch (cause) {
              setError(
                  `Could not prepare ticket proposals: ${String(cause)}`,
                );
            } finally {
              activity.stop();
              pending = false;
              setBusy(false);
            }
          }
          async function create() {
            if (busy() || incompleteFilename()) return;
            setBusy(true);
            pending = true;
            setError("");
            try {
              // Previously saved drafts and their original start choices must
              // accompany a retry, without submitting them as new drafts.
              const attempted = tickets();
              const result = await props.onCreateBatch(attempted, workspace(), saved());
              const created = result.created ?? [];
              setSaved((previous) => [
                ...previous,
                ...created.map((entry, index) => ({
                  ticket: entry.ticket ?? entry,
                  startInvestigation: Boolean(attempted[index]?.startInvestigation),
                })),
              ]);
              if (result.incompleteFilename) setIncompleteFilename(result.incompleteFilename);
              if (result.remaining?.length || result.incompleteFilename) {
                setRecovering(true);
                setTickets(result.remaining ?? attempted);
                setSelected((result.remaining ?? attempted).length ? "draft:0" : "saved:0");
                setError(
                  `Some tickets could not be saved. No work was started. ${result.error ?? ""}`,
                );
              } else if (result.startFailures?.length) {
                setTickets([]);
                setError(
                  `Tickets saved, but work could not start for some tickets: ${result.startFailures.map((failure) => `${failure.title}: ${failure.error}`).join("; ")}`,
                );
              } else {
                pending = false;
                setTickets([]);
                close();
              }
            } catch (cause) {
              setRecovering(true);
              setError(
                  `Could not create tickets: ${String(cause)}. Your edits are still here.`,
                );
            } finally {
              pending = false;
              setBusy(false);
            }
          }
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
                  <p>Saving left an incomplete file: {incompleteFilename()}. Inspect and recover it before trying again. Discarding proposals will not remove any files.</p>
                </Show>
                <Show when={saved().length || recovering()}>
                  <p>Workspace: {props.workspaceGroups?.().flatMap((group) => group.options).find((option) => option.value === workspaceId())?.label ?? workspaceId()}</p>
                  <p>
                    Saved tickets:{" "}
                    {saved()
                      .map(({ ticket }) => ticket.title ?? ticket.filename)
                      .join(", ")}
                  </p>
                </Show>
                <Show when={step() === 1 && props.disabled?.()}>
                  <p>Select an available model before preparing proposals.</p>
                </Show>
                <Show when={confirmAbandon()}>
                  <p>Discard the unsaved proposals? Already-saved tickets remain in this Workspace. No work will be started for them. <Show when={incompleteFilename()}>The incomplete file {incompleteFilename()} will remain; no files will be removed.</Show></p>
                </Show>
                <Show when={step() === 1}>
                  <form
                    id="multiple-ticket-idea-form"
                    class={styles.form}
                    onSubmit={propose}
                  >
                    <ProposalActivity active={busy()} items={activity.items} />
                    <Show when={props.workspaceSelector && !fixedWorkspace()}>
                      <FilterableSelect
                        id="multiple-ticket-workspace"
                        label="Workspace"
                        required
                        disabled={busy()}
                        searchLabel="Filter workspaces"
                        placeholder="Choose a Workspace"
                        value={workspaceId()}
                        groups={props.workspaceGroups?.() ?? []}
                        onChange={(id) => { if (!pending) setWorkspaceId(id); }}
                      />
                    </Show>
                    <label for="multiple-ticket-idea">
                      What would you like these tickets to capture?
                    </label>
                    <TextArea
                      id="multiple-ticket-idea"
                      rows="7"
                      required
                      value={idea()}
                      disabled={busy()}
                      onInput={(event) => setIdea(event.currentTarget.value)}
                      placeholder="Describe the work or provide a source…"
                    />
                  </form>
                </Show>
                <Show when={step() === 2 && tickets().length}>
                  <label class={styles.startWorkOption}>
                    <Checkbox
                      checked={
                        tickets().length > 0 &&
                        tickets().every((ticket) => ticket.startInvestigation) &&
                        saved().every((ticket) => ticket.startInvestigation)
                      }
                      disabled={busy()}
                      onChange={(event) => {
                        const checked = event.currentTarget.checked;
                        setTickets((items) =>
                          items.map((item) => ({
                            ...item,
                            startInvestigation: checked,
                          })),
                        );
                        setSaved((items) => items.map((item) => ({ ...item, startInvestigation: checked })));
                      }}
                    />
                    <span>
                      <strong>Start all tickets</strong>
                    </span>
                  </label>
                  <Show when={tickets().some((ticket) => !ticket.title.trim() || !ticket.body.trim())}>
                    <p>Complete the title and Markdown body for tickets marked “Needs attention” before creating tickets.</p>
                  </Show>
                  <div class={reviewStyles.columns}>
                    <section class={reviewStyles.listPane} aria-label="Proposed tickets">
                      <ul class={reviewStyles.list}>
                        <Index each={saved()}>
                          {(entry, index) => (
                            <li>
                              <Button type="button" class={reviewStyles.selectTicket}
                                aria-pressed={selected() === `saved:${index}`}
                                onClick={() => setSelected(`saved:${index}`)}>
                                {entry().ticket.title || entry().ticket.filename} (saved)
                              </Button>
                            </li>
                          )}
                        </Index>
                        <Index each={tickets()}>
                          {(ticket, index) => (
                            <li>
                              <Button type="button" class={reviewStyles.selectTicket}
                                aria-pressed={selected() === `draft:${index}`}
                                onClick={() => setSelected(`draft:${index}`)}>
                                {ticket().title || `Ticket ${index + 1}`}
                                {(!ticket().title.trim() || !ticket().body.trim()) && " (Needs attention)"}
                              </Button>
                            </li>
                          )}
                        </Index>
                      </ul>
                    </section>
                    <section class={reviewStyles.detail} aria-label="Selected ticket">
                      <Index each={saved()}>
                        {(entry, index) => (
                          <Show when={selected() === `saved:${index}`}>
                            <WorkspaceTicketContent
                              content={() => entry().ticket.content}
                              title={() => entry().ticket.title || entry().ticket.filename}
                              status={() => entry().ticket.status}
                            />
                            <label class={styles.startWorkOption}>
                              <Checkbox checked={entry().startInvestigation} disabled={busy()}
                                onChange={(event) => {
                                  const checked = event.currentTarget.checked;
                                  setSaved((items) => items.map((item, i) => i === index ? { ...item, startInvestigation: checked } : item));
                                }} />
                              <span>Start work</span>
                            </label>
                          </Show>
                        )}
                      </Index>
                      <Index each={tickets()}>
                        {(ticket, index) => (
                          <Show when={selected() === `draft:${index}`}>
                            <section class={styles.form} aria-label={`Ticket ${index + 1}`}>
                              <label for={`batch-title-${index}`}>Title</label>
                              <Input id={`batch-title-${index}`} value={ticket().title} disabled={busy()}
                                onInput={(event) => update(index, { title: event.currentTarget.value })} />
                              <label for={`batch-body-${index}`}>Markdown body</label>
                              <TextArea id={`batch-body-${index}`} rows="8" value={ticket().body} disabled={busy()}
                                onInput={(event) => update(index, { body: event.currentTarget.value })} />
                              <p class={styles.note}>Status: draft</p>
                              <label class={styles.startWorkOption}>
                                <Checkbox checked={ticket().startInvestigation} disabled={busy()}
                                  onChange={(event) => update(index, { startInvestigation: event.currentTarget.checked })} />
                                <span>Start work</span>
                              </label>
                            </section>
                          </Show>
                        )}
                      </Index>
                    </section>
                  </div>
                </Show>
              </>
            ),
            footer: (
              <div class={styles.actions}>
                <Show when={step() === 2 && !saved().length && !incompleteFilename() && !recovering()}>
                  <Button
                    type="button"
                    disabled={busy()}
                    onClick={() => {
                      setStep(1);
                      setError("");
                    }}
                  >
                    Back
                  </Button>
                </Show>
                <Button type="button" disabled={busy() || Boolean(incompleteFilename())} onClick={close}>
                  {saved().length ? "Close" : tickets().length || step() === 1 ? "Cancel" : "Close"}
                </Button>
                <Show when={(saved().length && tickets().length) || incompleteFilename() || recovering()}>
                  <Show when={confirmAbandon()} fallback={
                    <Button type="button" disabled={busy()} onClick={() => setConfirmAbandon(true)}>Discard unsaved proposals…</Button>
                  }>
                    <Button type="button" disabled={busy()} onClick={() => setConfirmAbandon(false)}>Keep proposals</Button>
                    <Button type="button" disabled={busy()} onClick={() => {
                      if (pending) return;
                      setIncompleteFilename("");
                      setTickets([]);
                      close();
                      reset();
                    }}>Confirm discard</Button>
                  </Show>
                </Show>
                <Show when={step() === 1}>
                  <Button
                    type="submit"
                    form="multiple-ticket-idea-form"
                    variant="primary"
                    disabled={busy() || props.disabled?.() || !workspace() || !idea().trim()}
                  >
                    {busy() ? "Preparing…" : "Review proposals"}
                  </Button>
                </Show>
                <Show when={step() === 2 && tickets().length && !confirmAbandon()}>
                  <Button
                    type="button"
                    variant="primary"
                    disabled={
                      busy() || Boolean(incompleteFilename()) ||
                      tickets().some(
                        (ticket) => !ticket.title.trim() || !ticket.body.trim(),
                      )
                    }
                    onClick={create}
                  >
                    {busy() ? "Creating…" : "Create tickets"}
                  </Button>
                </Show>
              </div>
            ),
          };
        }}
      />
    </>
  );
}
