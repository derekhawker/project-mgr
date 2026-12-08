import { ActionMenu, ActionMenuItem, ActionMenuSeparator } from "@ui-lib";
import styles from "../../application/navigation.module.css";

export function NewWorkMenu(props) {
  const choose = (type) => props.onChoose(type);
  return (
    <div id="new-work-menu" class={styles.newWork}>
      <ActionMenu
        class={styles.newWorkDisclosure}
        triggerClass={styles.newWorkTrigger}
        contentClass={styles.newWorkActions}
        label="Create…"
        direction="up"
        actionsLabel="Choose what to create"
      >
        <ActionMenuItem
          data-new-work-type="quick_request"
          onClick={() => choose("quick_request")}
        >
          Create Quick Request
        </ActionMenuItem>
        <ActionMenuSeparator />
        <ActionMenuItem data-new-work-type="ticket" onClick={() => choose("ticket")}>
          Create Ticket
        </ActionMenuItem>
        <ActionMenuItem data-new-work-type="ticket_from_session" disabled={!props.activeSessionId?.()} onClick={() => choose("ticket_from_session")}>
          Create from current session
        </ActionMenuItem>
        <ActionMenuItem
          data-new-work-type="multiple_tickets"
          onClick={() => choose("multiple_tickets")}
        >
          Create Multiple Tickets
        </ActionMenuItem>
        <ActionMenuSeparator />
        <ActionMenuItem
          data-new-work-type="workspace"
          onClick={() => choose("workspace")}
        >
          Create Workspace
        </ActionMenuItem>
      </ActionMenu>
    </div>
  );
}
