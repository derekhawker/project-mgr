import { ActionMenuItem } from "@ui-lib";
import { For, Show, createEffect, onCleanup } from "solid-js";
import styles from "./ChangeReviewOverrideMenu.module.css";

export function ChangeReviewOverrideMenu(props) {
  let menuElement;
  let firstItem;

  const close = () => {
    const trigger = props.menu()?.trigger;
    props.onClose();
    if (trigger?.isConnected) trigger.focus({ preventScroll: true });
  };

  createEffect(() => {
    if (!props.menu()) return;
    const dismissOutside = (event) => {
      if (!menuElement?.contains(event.target)) close();
    };
    const onKeyDown = (event) => {
      if (event.key === "Escape") {
        event.preventDefault();
        close();
        return;
      }
      if (!menuElement || !["ArrowDown", "ArrowUp", "Home", "End"].includes(event.key))
        return;
      const items = [...menuElement.querySelectorAll("button:not(:disabled)")];
      if (!items.length) return;
      event.preventDefault();
      const current = items.indexOf(document.activeElement);
      const next =
        event.key === "Home"
          ? 0
          : event.key === "End"
            ? items.length - 1
            : (current + (event.key === "ArrowDown" ? 1 : -1) + items.length) %
              items.length;
      items[next].focus();
    };
    document.addEventListener("pointerdown", dismissOutside, true);
    document.addEventListener("contextmenu", dismissOutside, true);
    document.addEventListener("keydown", onKeyDown, true);
    onCleanup(() => {
      document.removeEventListener("pointerdown", dismissOutside, true);
      document.removeEventListener("contextmenu", dismissOutside, true);
      document.removeEventListener("keydown", onKeyDown, true);
    });
  });

  createEffect(() => {
    const currentMenu = props.menu();
    if (!currentMenu) return;
    queueMicrotask(() => {
      if (props.menu() !== currentMenu || !menuElement) return;
      const rect = menuElement.getBoundingClientRect();
      const x = Math.max(8, Math.min(currentMenu.x, innerWidth - rect.width - 8));
      const y = Math.max(8, Math.min(currentMenu.y, innerHeight - rect.height - 8));
      menuElement.style.left = `${x}px`;
      menuElement.style.top = `${y}px`;
      firstItem?.focus({ preventScroll: true });
    });
  });

  return (
    <Show when={props.menu()}>
      {(menu) => (
        <div
          ref={menuElement}
          class={styles.menu}
          role="menu"
          aria-label={`Set category for ${menu().scope === "directory" ? "folder" : "file"} ${menu().path}`}
          style={{ left: `${menu().x}px`, top: `${menu().y}px` }}
        >
          <p class={styles.heading}>
            {menu().scope === "directory" ? "Folder category" : "File category"}
          </p>
          <Show when={props.effectiveOverride()}>
            {(override) => (
              <p class={styles.current}>
                Inherited override: {props.categoryLabel(override().categoryId)}
                {override().scope === "directory" ? ` · ${override().path}` : ""}
              </p>
            )}
          </Show>
          <For each={props.categories}>
            {(category, index) => (
              <ActionMenuItem
                ref={(element) => {
                  if (index() === 0) firstItem = element;
                }}
                role="menuitem"
                disabled={props.busy()}
                onClick={() => {
                  void props.onChoose(menu(), category.id);
                  props.onClose();
                }}
              >
                Mark as {category.label}
              </ActionMenuItem>
            )}
          </For>
          <Show when={props.directOverride()}>
            <ActionMenuItem
              role="menuitem"
              disabled={props.busy()}
              onClick={() => {
                void props.onChoose(menu(), null);
                props.onClose();
              }}
            >
              Clear {menu().scope === "directory" ? "folder" : "file"} override
            </ActionMenuItem>
          </Show>
          <ActionMenuItem role="menuitem" onClick={close}>
            Cancel
          </ActionMenuItem>
        </div>
      )}
    </Show>
  );
}
