import { createSignal } from "solid-js";
import { Button, ErrorMessage, Icon, IconButton, Input, Modal } from "@ui-lib";
import styles from "./WorkspaceNameModal.module.css";

/** Small, workspace-scoped name editor. */
export function WorkspaceNameModal(props) {
  const [open, setOpen] = createSignal(false);
  const [name, setName] = createSignal("");
  const [busy, setBusy] = createSignal(false);
  const [error, setError] = createSignal("");

  function openDialog() {
    setName(props.workspaceName() || "");
    setError("");
    setOpen(true);
  }

  async function save(event) {
    event?.preventDefault();
    if (busy()) return;
    setBusy(true);
    setError("");
    try {
      await props.onSave(name());
      setOpen(false);
    } catch (cause) {
      setError(String(cause));
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <IconButton
        type="button"
        class={styles.editButton}
        label="Edit workspace name"
        onClick={openDialog}
      >
        <Icon name="pencil" />
      </IconButton>
      <Modal
        open={open}
        title="Edit workspace name"
        onCloseRequest={() => setOpen(false)}
        renderContent={() => ({
          body: (
            <form
              class={styles.form}
              onSubmit={save}
              onKeyDown={(event) => {
                if (event.key === "Enter") void save(event);
              }}
            >
              <label for="workspace-name-input">Workspace name</label>
              <Input
                id="workspace-name-input"
                value={name()}
                onInput={(event) => setName(event.currentTarget.value)}
                autofocus
                required
              />
              <ErrorMessage message={error()} />
            </form>
          ),
          footer: (
            <div class={styles.actions}>
              <Button
                type="button"
                disabled={busy()}
                onClick={() => setOpen(false)}
              >
                Cancel
              </Button>
              <Button
                type="button"
                variant="primary"
                disabled={busy()}
                onClick={() => save()}
              >
                Save
              </Button>
            </div>
          ),
        })}
      />
    </>
  );
}
