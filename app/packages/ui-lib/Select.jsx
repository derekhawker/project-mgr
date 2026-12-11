import { createUniqueId, For, Show, splitProps } from "solid-js";
import { ActionMenu } from "./action-menu/ActionMenu.jsx";
import { ActionMenuItem } from "./action-menu/ActionMenuItem.jsx";
import { Icon } from "./Icon.jsx";
import styles from "./Select.module.css";
import inlineStyles from "./InlineSelect.module.css";

/** A labelled choice control with native form validity and an ActionMenu popup. */
export function Select(props) {
  const generatedId = createUniqueId();
  const [local, rest] = splitProps(props, [
    "id",
    "label",
    "options",
    "value",
    "onChange",
    "required",
    "disabled",
    "class",
    "className",
    "name",
    "placeholder",
    "aria-busy",
    "aria-describedby",
    "portal",
    "inlineLabel",
  ]);
  const options = () => local.options || [];
  const selected = () =>
    options().find((option) => String(option.value) === String(local.value));
  const selectedLabel = () =>
    selected()?.label || local.placeholder || "Choose an option";
  const triggerId = () => local.id || `select-${generatedId}`;
  const id = () => triggerId();

  return (
    <div class={`${styles.select} ${local.inlineLabel ? inlineStyles.root : ""} ${local.class || local.className || ""}`}>
      <Show when={local.label && !local.inlineLabel}>
        <label
          id={`${id()}-label`}
          for={triggerId()}
          onClick={() => document.getElementById(triggerId())?.focus()}
        >
          {local.label}
        </label>
      </Show>
      <ActionMenu
        triggerProps={rest}
        triggerId={triggerId()}
        contentId={`${id()}-options`}
        label={`${local.label ? `${local.label}: ` : ""}${selectedLabel()}`}
        triggerText={local.inlineLabel && local.label ? `${local.label}: ${selectedLabel()}` : selectedLabel()}
        actionsLabel={local.label || "Choose an option"}
        triggerRole="combobox"
        triggerHasPopup="listbox"
        triggerLabelledBy={local.label && !local.inlineLabel ? `${id()}-label ${id()}-current` : undefined}
        triggerDescribedBy={local["aria-describedby"]}
        triggerBusy={local["aria-busy"]}
        triggerClass={`${styles.trigger} ${local.inlineLabel ? `${styles.inlineTrigger} ${inlineStyles.control}` : ""}`}
        contentClass={styles.options}
        contentRole="listbox"
        portal={local.portal !== false}
        surfaceVariant="neutral"
        disabled={local.disabled}
      >
        <For each={options()}>
          {(option) => (
            <ActionMenuItem
              role="option"
              data-value={String(option.value)}
              aria-selected={String(String(option.value) === String(local.value))}
              disabled={option.disabled}
              ref={(element) => {
                element?.addEventListener("click", () => {
                  local.onChange?.(option.value);
                  element.closest("details")?.removeAttribute("open");
                });
              }}
            >
              {option.label}
              <Show when={String(option.value) === String(local.value)}>
                <Icon name="check" />
              </Show>
            </ActionMenuItem>
          )}
        </For>
      </ActionMenu>
      <span id={`${id()}-current`} class={styles.accessibleValue}>
        {selectedLabel()}
      </span>
      <input
        id={`${id()}-value`}
        class={styles.validation}
        type="text"
        name={local.name}
        value={local.value ?? ""}
        required={local.required}
        disabled={local.disabled}
        aria-hidden="true"
        tabIndex={-1}
        onInvalid={(event) => {
          event.preventDefault();
          document.getElementById(triggerId())?.focus();
        }}
      />
    </div>
  );
}
