import { createMemo, Index, Show } from "solid-js";
import { Checkbox, Icon, IconButton } from "@ui-lib";
import { DeleteButton } from "../../components/DeleteButton.tsx";
import { NavigationItem } from "../../components/NavigationItem.tsx";
import { OpenItemButton } from "../../components/OpenItemButton.tsx";
import { formatQuickRequestDate } from "./quickRequestDate.ts";
import { quickRequestTitle } from "./quickRequestTitle.ts";
import styles from "./QuickRequestList.module.css";

export function QuickRequestList(props) {
  const records = () => props.records();
  return (
    <Show when={records().length > 0} fallback={null}>
      <Index each={records()}>
        {(record) => {
          const prompt = () => record().prompt ?? "Prompt unavailable";
          const title = () => quickRequestTitle(record());
          const date = createMemo(() =>
            formatQuickRequestDate(
              record().task.quickRequest?.createdAt ?? record().task.createdAt,
            ),
          );
          return (
            <li
              classList={{
                "quick-request-navigation-item": !props.history(),
                [styles.row]: props.history(),
              }}
            >
              <Show when={!props.history()}>
                <NavigationItem
                  current={props.selectedId() === record().task.id}
                  title={prompt()}
                  onClick={() => props.onOpen(record())}
                >
                  <span class={styles.navigationPrompt}>{prompt()}</span>
                </NavigationItem>
              </Show>
              <Show when={props.history() && props.deleteMode?.()}>
                <label class={styles.select}>
                  <Checkbox
                    aria-label={`Select Quick Request for deletion: ${title()}`}
                    checked={props.selectedDeleteIds().has(record().task.id)}
                    onChange={() => props.onToggleDelete(record().task.id)}
                  />
                  <span class={styles.title}>{title()}</span>
                </label>
              </Show>
              <Show when={props.history() && !props.deleteMode?.()}>
                <span class={styles.titleGroup}>
                  <IconButton
                    class={styles.pinButton}
                    variant="ghost"
                    aria-label={`${record().task.quickRequest?.pinned ? "Unpin" : "Pin"} Quick Request: ${title()}`}
                    aria-pressed={Boolean(record().task.quickRequest?.pinned)}
                    onClick={() => props.onPin?.(record(), !record().task.quickRequest?.pinned)}
                  >
                    <Icon
                      name={record().task.quickRequest?.pinned ? "pinFilled" : "pin"}
                    />
                  </IconButton>
                  <span class={styles.title} title={title()}>
                    {title()}
                  </span>
                </span>
              </Show>
              <Show when={props.history()}>
                <time
                  class={styles.date}
                  dateTime={date().dateTime}
                  aria-label={`Created ${date().label}`}
                  title={date().label}
                >
                  {date().label}
                </time>
              </Show>
              <Show when={props.history()}>
                <OpenItemButton
                  itemType="Quick Request"
                  itemName={title()}
                  onClick={() => props.onOpen(record())}
                />
              </Show>
              <Show when={props.history() && !props.deleteMode?.()}>
                <DeleteButton
                  itemName={`Quick Request: ${title()}`}
                  onClick={() => props.onDelete(record())}
                />
              </Show>
            </li>
          );
        }}
      </Index>
    </Show>
  );
}
