import {
  createEffect,
  For,
  Index,
  Show,
  createSignal,
  onCleanup,
  onMount,
} from "solid-js";
import { ActionMenuItem, Icon, IconButton } from "@ui-lib";
import { NavigationItem } from "../../../components/NavigationItem.tsx";
import { TicketSessionIndicator } from "../../../components/TicketSessionIndicator.tsx";
import { recordUiDiagnostic } from "../../../lib/uiDiagnostics.ts";
import { TicketTreeGroup } from "./TicketTreeGroup.tsx";
import { CreateTicketIdeaModal } from "../tickets/CreateTicketIdeaModal.tsx";
import { CreateTicketsModal } from "../tickets/CreateTicketsModal.tsx";
import styles from "./WorkspaceNavigation.module.css";

/** Reactive Workspace navigation list; selection remains owned by the app shell. */
export function WorkspaceNavigation(props) {
  onMount(() => recordUiDiagnostic("WorkspaceNavigation", "mount"));
  onCleanup(() => recordUiDiagnostic("WorkspaceNavigation", "dispose"));
  const expandedByLabel = new Map();
  const [contextMenu, setContextMenu] = createSignal(null);
  let contextMenuElement;
  const showContextMenu = (event, workspace, ticket) => {
    event.preventDefault();
    setContextMenu({ x: event.clientX, y: event.clientY, workspace, ticket });
  };
  createEffect(() => {
    if (!contextMenu()) return;
    const dismissOutside = (event) => {
      if (!contextMenuElement?.contains(event.target)) setContextMenu(null);
    };
    document.addEventListener("pointerdown", dismissOutside, true);
    document.addEventListener("contextmenu", dismissOutside, true);
    onCleanup(() => {
      document.removeEventListener("pointerdown", dismissOutside, true);
      document.removeEventListener("contextmenu", dismissOutside, true);
    });
  });
  const expansionFor = (workspaceId) => {
    if (!expandedByLabel.has(workspaceId)) {
      expandedByLabel.set(workspaceId, createSignal(true));
    }
    return expandedByLabel.get(workspaceId);
  };
  const regularWorkspaces = () =>
    (props.data()?.workspaces || [])
      .filter((workspace) => workspace.kind === "regular")
      .sort((a, b) =>
        a.name.localeCompare(b.name, undefined, { sensitivity: "base" }),
      );
  const activeWorkspaces = () =>
    regularWorkspaces().filter((workspace) => workspace.status === "active");
  const workspaceTickets = (workspaceId) =>
    props.data()?.workspaceTickets?.[workspaceId] || [];
  const workspacePickerGroups = () => {
    const ranked = activeWorkspaces()
      .map((workspace) => ({
        workspace,
        completedAt: workspaceTickets(workspace.id)
          .filter((ticket) => ticket.status === "done")
          .reduce(
            (latest, ticket) => Math.max(latest, ticket.modifiedAt || 0),
            0,
          ),
      }))
      .filter((entry) => entry.completedAt > 0)
      .sort(
        (a, b) =>
          b.completedAt - a.completedAt ||
          a.workspace.name.localeCompare(b.workspace.name, undefined, {
            sensitivity: "base",
          }),
      );
    const recent = ranked.slice(0, 20);
    const recentIds = new Set(recent.map((entry) => entry.workspace.id));
    const remaining = activeWorkspaces()
      .filter((workspace) => !recentIds.has(workspace.id))
      .sort((a, b) =>
        a.name.localeCompare(b.name, undefined, { sensitivity: "base" }),
      );
    return [
      {
        label: "Most recently completed",
        options: recent.map(({ workspace }) => ({
          value: workspace.id,
          label: workspace.name,
        })),
      },
      {
        label: "Other workspaces",
        options: remaining.map((workspace) => ({
          value: workspace.id,
          label: workspace.name,
        })),
      },
    ];
  };
  const displayedWorkspaceTickets = (workspaceId) =>
    workspaceTickets(workspaceId).filter(
      (ticket) =>
        ticket.hasWorkSession &&
        (ticket.status === "in_progress" ||
          ticket.status === "blocked" ||
          ticket.status === "draft"),
    );
  const sharedLabelKeys = () => {
    const owners = new Map();
    for (const workspace of regularWorkspaces()) {
      for (const ticket of displayedWorkspaceTickets(workspace.id)) {
        const key = ticket.projectLabel
          ? ticket.projectLabel.trim().replace(/\s+/gu, " ").toLowerCase()
          : "";
        if (!key) continue;
        if (!owners.has(key)) owners.set(key, new Set());
        owners.get(key).add(workspace.id);
      }
    }
    return new Set(
      [...owners]
        .filter(([, workspaceIds]) => workspaceIds.size > 1)
        .map(([key]) => key),
    );
  };
  const workspaceForLabel = (key) =>
    regularWorkspaces().find(
      (workspace) =>
        workspace.name.trim().replace(/\s+/gu, " ").toLowerCase() === key,
    ) ?? null;
  const sharedLabelGroups = () => {
    const shared = sharedLabelKeys();
    const groups = new Map();
    for (const workspace of regularWorkspaces()) {
      for (const ticket of displayedWorkspaceTickets(workspace.id)) {
        const key = ticket.projectLabel
          ? ticket.projectLabel.trim().replace(/\s+/gu, " ").toLowerCase()
          : "";
        if (!key || workspaceForLabel(key) || !shared.has(key)) continue;
        if (!groups.has(key))
          groups.set(key, {
            key,
            label: ticket.projectLabel.trim(),
            tickets: [],
          });
        groups.get(key).tickets.push({ ...ticket, workspace });
      }
    }
    return [...groups.values()]
      .map((group) => ({
        ...group,
        tickets: group.tickets.sort((a, b) => a.title.localeCompare(b.title)),
      }))
      .sort((a, b) => a.label.localeCompare(b.label));
  };
  const ticketsForWorkspaceGroup = (destination) => {
    const shared = sharedLabelKeys();
    return regularWorkspaces().flatMap((owner) =>
      displayedWorkspaceTickets(owner.id)
        .filter((ticket) => {
          const key = ticket.projectLabel
            ? ticket.projectLabel.trim().replace(/\s+/gu, " ").toLowerCase()
            : "";
          const labelWorkspace = workspaceForLabel(key);
          if (labelWorkspace) return labelWorkspace.id === destination.id;
          return owner.id === destination.id && (!key || !shared.has(key));
        })
        .map((ticket) => ({ ticket, owner })),
    );
  };
  const outstandingTicketCount = (workspaceId) =>
    workspaceTickets(workspaceId).filter((ticket) =>
      ["draft", "in_progress", "blocked"].includes(ticket.status),
    ).length;
  const workspaceIsCurrent = (workspace) =>
    props.selected()?.id === workspace.id &&
    !displayedWorkspaceTickets(workspace.id).some((ticket) =>
      props.isTicketCurrent?.(workspace, ticket),
    );
  const flatTickets = () =>
    activeWorkspaces()
      .flatMap((workspace) =>
        workspaceTickets(workspace.id)
          .filter((ticket) => ticket.hasWorkSession)
          .filter(
            (ticket) =>
              ticket.status !== "done" && ticket.status !== "cancelled",
          )
          .map((ticket) => ({ ...ticket, workspace })),
      )
      .sort(
        (a, b) =>
          b.modifiedAt - a.modifiedAt ||
          a.filename.localeCompare(b.filename) ||
          a.workspace.id.localeCompare(b.workspace.id),
      );
  const flatTicketGroups = () => {
    const groups = [];
    for (const ticket of flatTickets()) {
      const label = ticket.projectLabel?.trim() || ticket.workspace.name;
      const key = label.replace(/\s+/gu, " ").toLowerCase();
      const current = groups.at(-1);
      if (current?.key === key) current.tickets.push(ticket);
      else groups.push({ key, label, tickets: [ticket] });
    }
    return groups;
  };
  const ticketRow = (
    ticket,
    workspace,
    mode = "grouped",
    showWorkspace = false,
  ) => (
    <li>
      <NavigationItem
        class={
          mode === "grouped"
            ? styles.groupedTicketButton
            : styles.flatTicketButton
        }
        current={props.isTicketCurrent?.(workspace(), ticket())}
        onPointerEnter={() =>
          recordUiDiagnostic("WorkspaceNavigation", "ticket-pointer-enter")
        }
        onPointerLeave={() =>
          recordUiDiagnostic("WorkspaceNavigation", "ticket-pointer-leave")
        }
        onClick={() => {
          recordUiDiagnostic("WorkspaceNavigation", "ticket-click");
          if (
            mode === "grouped" &&
            (ticket().archived ||
              ["done", "cancelled"].includes(ticket().status))
          )
            props.onSelectTicket(workspace(), ticket());
          else props.onWork(workspace(), ticket().filename);
        }}
        onContextMenu={(event) => showContextMenu(event, workspace(), ticket())}
      >
        <Show when={ticket().status === "blocked"}>
          <Icon name="circleX" muted />
        </Show>
        <span class={styles.ticketTitleGroup}>
          <TicketSessionIndicator
            ticketStatus={ticket().status}
            hasWorkSession={ticket().hasWorkSession}
            opencodeStatus={ticket().opencodeStatus}
          />
          <span class={styles.ticketTitle}>
            <Show when={showWorkspace}>
              <span class={styles.workspaceBadge} title={workspace().name}>
                {workspace().name}
              </span>
              <span class={styles.workspaceBadgeSeparator} aria-hidden="true">
                ·
              </span>
            </Show>
            {ticket().title}
          </span>
        </span>
      </NavigationItem>
    </li>
  );

  return (
    <>
      <CreateTicketsModal
        hideTrigger
        openEvent="open-multiple-tickets"
        workspaceSelector
        workspaceGroups={workspacePickerGroups}
        disabled={props.ticketCreateDisabled}
        onProposeBatch={props.onProposeTicketBatch}
        onCreateBatch={props.onCreateTicketBatch}
        onTicketsCreated={props.onTicketsCreated}
      />
      <CreateTicketIdeaModal
        hideTrigger
        openEvent="open-ticket-from-session"
        sessionMode
        workspaceSelector
        workspaceGroups={workspacePickerGroups}
        disabled={props.ticketCreateDisabled}
        onPropose={props.onProposeTicketFromSession}
        onCreate={props.onCreateTicket}
        onTicketCreated={props.onTicketCreated}
      />
      <CreateTicketIdeaModal
        hideTrigger
        openEvent="open-ticket-idea"
        workspaceSelector
        workspaceGroups={workspacePickerGroups}
        disabled={props.ticketCreateDisabled}
        onPropose={props.onProposeTicket}
        onCreate={props.onCreateTicket}
        onTicketCreated={props.onTicketCreated}
      />
      <div
        id="ticket-sidebar-list"
        role="tabpanel"
        aria-labelledby={
          props.viewMode() === "workspaces"
            ? "ticket-sidebar-workspaces"
            : "ticket-sidebar-tickets"
        }
        aria-busy={String(props.busy())}
      >
        <ul id="workspace-list">
          <Show
            when={regularWorkspaces().length > 0}
            fallback={
              <li class={styles.emptyState}>
                No workspaces yet. Use <strong>Create</strong> to create one.
              </li>
            }
          >
            <Show
              when={props.viewMode() === "workspaces"}
              fallback={
                <>
                  <Show
                    when={flatTickets().length > 0}
                    fallback={
                      <li class={styles.emptyState}>
                        No tickets with sessions.
                      </li>
                    }
                  >
                    <Index each={flatTicketGroups()}>
                      {(group) => (
                        <TicketTreeGroup label={group().label}>
                          <Index each={group().tickets}>
                            {(item) =>
                              ticketRow(
                                () => item(),
                                () => item().workspace,
                                "flat",
                              )
                            }
                          </Index>
                        </TicketTreeGroup>
                      )}
                    </Index>
                  </Show>
                </>
              }
            >
              <For each={sharedLabelGroups()}>
                {(group) => (
                  <li class={styles.ticketHeading}>
                    <h3>{group.label}</h3>
                    <ul class={styles.ticketChildren}>
                      <For each={group.tickets}>
                        {(item) =>
                          ticketRow(
                            () => item,
                            () => item.workspace,
                            "grouped",
                            true,
                          )
                        }
                      </For>
                    </ul>
                  </li>
                )}
              </For>
              <Index each={regularWorkspaces()}>
                {(workspace) => {
                  const tickets = () =>
                    ticketsForWorkspaceGroup(workspace()).sort(
                      (a, b) =>
                        b.ticket.modifiedAt - a.ticket.modifiedAt ||
                        a.ticket.filename.localeCompare(b.ticket.filename),
                    );
                  const isExpanded = () => expansionFor(workspace().id)[0]();
                  const setExpanded = (value) =>
                    expansionFor(workspace().id)[1](value);
                  return (
                    <li class={styles.workspaceGroup}>
                      <div class={styles.workspaceRow}>
                        <NavigationItem
                          class={styles.workspaceButton}
                          current={workspaceIsCurrent(workspace())}
                          onPointerEnter={() =>
                            recordUiDiagnostic(
                              "WorkspaceNavigation",
                              "workspace-pointer-enter",
                            )
                          }
                          onPointerLeave={() =>
                            recordUiDiagnostic(
                              "WorkspaceNavigation",
                              "workspace-pointer-leave",
                            )
                          }
                          onClick={() => props.onSelect(workspace())}
                        >
                          <span class={styles.workspaceName}>
                            {workspace().name}
                          </span>
                          <span
                            class={styles.ticketCount}
                            aria-label={`${outstandingTicketCount(workspace().id)} outstanding tickets`}
                            title={`${outstandingTicketCount(workspace().id)} outstanding tickets`}
                          >
                            {outstandingTicketCount(workspace().id)}
                          </span>
                        </NavigationItem>
                        <Show when={tickets().length > 0}>
                          <IconButton
                            class={styles.workspaceDisclosure}
                            label={`${isExpanded() ? "Collapse" : "Expand"} ${workspace().name} tickets`}
                            aria-expanded={String(isExpanded())}
                            onClick={() => setExpanded((current) => !current)}
                          >
                            <Icon name="chevron" muted />
                          </IconButton>
                        </Show>
                      </div>
                      <Show when={isExpanded() && tickets().length > 0}>
                        <ul class={styles.ticketChildren}>
                          <Index each={tickets()}>
                            {(item) =>
                              ticketRow(
                                () => item().ticket,
                                () => item().owner,
                                "grouped",
                                item().owner.id !== workspace().id,
                              )
                            }
                          </Index>
                        </ul>
                      </Show>
                    </li>
                  );
                }}
              </Index>
            </Show>
          </Show>
        </ul>
      </div>
      <Show when={contextMenu()}>
        {(menu) => (
          <>
            <div
              ref={contextMenuElement}
              class={styles.ticketContextMenu}
              role="menu"
              style={{ left: `${menu().x}px`, top: `${menu().y}px` }}
            >
              <ActionMenuItem
                role="menuitem"
                onClick={() => {
                  props.onChangeLabel(menu().workspace, menu().ticket);
                  setContextMenu(null);
                }}
              >
                Change label…
              </ActionMenuItem>
            </div>
          </>
        )}
      </Show>
    </>
  );
}
