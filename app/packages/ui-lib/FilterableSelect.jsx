import {
  createEffect,
  createMemo,
  createSignal,
  createUniqueId,
  For,
  onCleanup,
  Show,
  untrack,
} from "solid-js";
import { Portal } from "solid-js/web";
import { ActionMenuItem } from "./action-menu/ActionMenuItem.jsx";
import { Input } from "./Input.jsx";
import styles from "./FilterableSelect.module.css";
import inlineStyles from "./InlineSelect.module.css";

/** Searchable listbox; arrows move, Enter selects, Escape closes. */
export function FilterableSelect(props) {
  const generatedId = createUniqueId();
  const id = () => props.id || `filterable-select-${generatedId}`;
  const [open, setOpen] = createSignal(false);
  const [query, setQuery] = createSignal("");
  const [activeIndex, setActiveIndex] = createSignal(-1);
  const [popupStyle, setPopupStyle] = createSignal({ visibility: "hidden" });
  let root;
  let input;
  let popup;
  let popupDialog;
  const disabled = () =>
    typeof props.disabled === "function" ? props.disabled() : props.disabled;
  createEffect(() => {
    if (props.autoOpen && !disabled()) untrack(openList);
    else setOpen(false);
  });
  createEffect(() => {
    if (!props.autoFocus || disabled()) return;
    queueMicrotask(() => input?.focus());
  });
  const groups = () =>
    props.groups ?? [{ label: "", options: props.options ?? [] }];
  const options = createMemo(() =>
    groups().flatMap((group) =>
      group.options.map((option) => ({ ...option, group: group.label })),
    ),
  );
  const filtered = createMemo(() => {
    const term = query().trim().toLocaleLowerCase();
    return options().filter(
      (option) => !term || option.label.toLocaleLowerCase().includes(term),
    );
  });
  const selected = () =>
    options().find((option) => String(option.value) === String(props.value));
  const openList = () => {
    if (disabled()) return;
    if (open()) return;
    setQuery("");
    setActiveIndex(filtered().findIndex((option) => !option.disabled));
    setOpen(true);
    queueMicrotask(() => {
      positionPopup();
      input?.focus();
    });
  };
  const popupMount = () => root?.closest("dialog") ?? document.body;
  const positionPopup = () => {
    if (!open() || !input || !popup) return;
    const anchor = (props.inlineLabel ? input.closest(`.${styles.inlineControl}`) : input)?.getBoundingClientRect();
    if (!anchor) return;
    const dialog = root?.closest("dialog");
    const frame = dialog?.getBoundingClientRect();
    const viewportHeight = window.visualViewport?.height ?? window.innerHeight;
    const below = (frame?.bottom ?? viewportHeight) - anchor.bottom;
    const above = anchor.top - (frame?.top ?? 0);
    const groupCount = renderedGroups().filter((group) => group.label).length;
    const desired = Math.min(
      288,
      Math.max(72, filtered().length * 36 + groupCount * 28 + 8),
    );
    const openDown = below >= desired || (above < desired && below >= above);
    const available = Math.max(1, (openDown ? below : above) - 8);
    const left = frame ? anchor.left - frame.left : anchor.left;
    setPopupStyle({
      position: frame ? "absolute" : "fixed",
      left: `${Math.max(0, left)}px`,
      width: `${anchor.width}px`,
      maxHeight: `${Math.min(360, available)}px`,
      top: openDown
        ? `${frame ? anchor.bottom - frame.top : anchor.bottom}px`
        : undefined,
      bottom: openDown
        ? undefined
        : `${frame ? frame.bottom - anchor.top : viewportHeight - anchor.top}px`,
      zIndex: 1000,
      visibility: "visible",
    });
  };
  const releaseDialogPopup = () => {
    if (!popupDialog) return;
    const count = Math.max(
      0,
      Number(popupDialog.dataset.uiPopupCount || 0) - 1,
    );
    if (count) popupDialog.dataset.uiPopupCount = String(count);
    else {
      delete popupDialog.dataset.uiPopupCount;
      popupDialog.removeAttribute("data-ui-popup-open");
    }
    popupDialog = undefined;
  };
  createEffect(() => {
    if (!open()) {
      releaseDialogPopup();
      return;
    }
    const dialog = root?.closest("dialog");
    if (dialog && popupDialog !== dialog) {
      releaseDialogPopup();
      popupDialog = dialog;
      dialog.dataset.uiPopupCount = String(
        Number(dialog.dataset.uiPopupCount || 0) + 1,
      );
      dialog.setAttribute("data-ui-popup-open", "");
    }
    const reposition = () => positionPopup();
    window.addEventListener("resize", reposition);
    document.addEventListener("scroll", reposition, true);
    queueMicrotask(reposition);
    onCleanup(() => {
      window.removeEventListener("resize", reposition);
      document.removeEventListener("scroll", reposition, true);
    });
  });
  onCleanup(releaseDialogPopup);
  const choose = (option) => {
    if (!option || option.disabled) return;
    props.onChange?.(option.value);
    setOpen(false);
    setQuery("");
    setActiveIndex(-1);
  };
  const onKeyDown = (event) => {
    if (!open() && ["ArrowDown", "ArrowUp", "Enter"].includes(event.key)) {
      event.preventDefault();
      openList();
      if (event.key === "ArrowDown")
        setActiveIndex(filtered().findIndex((option) => !option.disabled));
      else if (event.key === "ArrowUp")
        setActiveIndex(filtered().findLastIndex((option) => !option.disabled));
      return;
    }
    if (!open()) return;
    if (event.key === "Escape") {
      event.preventDefault();
      setOpen(false);
      setQuery("");
      setActiveIndex(-1);
      return;
    }
    if (["ArrowDown", "ArrowUp", "Home", "End"].includes(event.key)) {
      event.preventDefault();
      if (event.key === "Home") {
        setActiveIndex(filtered().findIndex((option) => !option.disabled));
        return;
      }
      if (event.key === "End") {
        setActiveIndex(filtered().findLastIndex((option) => !option.disabled));
        return;
      }
      const direction = event.key === "ArrowDown" ? 1 : -1;
      setActiveIndex((current) => {
        if (!filtered().some((option) => !option.disabled)) return -1;
        let next =
          current < 0 ? (direction > 0 ? -1 : filtered().length) : current;
        do {
          next += direction;
          if (next < 0 || next >= filtered().length) return current;
        } while (filtered()[next]?.disabled);
        return next;
      });
      return;
    }
    if (event.key === "Enter") {
      event.preventDefault();
      if (!filtered().length) return;
      choose(
        activeIndex() < 0
          ? filtered().find((option) => !option.disabled)
          : filtered()[activeIndex()],
      );
    }
  };
  const renderedGroups = createMemo(() => {
    const visible = filtered();
    return groups()
      .map((group) => ({
        label: group.label,
        options: visible.filter((option) => option.group === group.label),
      }))
      .filter((group) => group.options.length);
  });
  createEffect(() => {
    const index = activeIndex();
    if (!open() || index < 0) return;
    queueMicrotask(() => {
      if (!open() || activeIndex() !== index || !popup) return;
      const option = popup.querySelector(`[data-option-index="${index}"]`);
      if (!option) return;
      const bounds = popup.getBoundingClientRect();
      const row = option.getBoundingClientRect();
      if (row.top < bounds.top) popup.scrollTop += row.top - bounds.top;
      else if (row.bottom > bounds.bottom)
        popup.scrollTop += row.bottom - bounds.bottom;
    });
  });
  return (
    <div class={`${styles.root} ${props.inlineLabel ? inlineStyles.root : ""}`} ref={root}>
      <Show when={props.label && !props.inlineLabel}>
        <label for={`${id()}-trigger`}>{props.label}</label>
      </Show>
      <div class={props.inlineLabel ? `${styles.inlineControl} ${inlineStyles.control}` : undefined}>
      <Show when={props.inlineLabel && props.label}>
        <label for={`${id()}-trigger`} class={styles.inlineLabel}>{props.label}: </label>
      </Show>
      <div class={props.inlineLabel ? styles.inlineInputSize : undefined}>
      <Show when={props.inlineLabel}>
        <span aria-hidden="true" class={styles.inputSizer}>{selected()?.label || props.placeholder || "Search…"}</span>
      </Show>
      <Input
        id={`${id()}-trigger`}
        ref={input}
        type="text"
        class={`${styles.input} ${props.inlineLabel ? styles.inlineInput : ""}`}
        role="combobox"
        aria-haspopup="listbox"
        aria-expanded={String(open())}
        aria-controls={`${id()}-listbox`}
        aria-autocomplete="list"
        aria-label={props.searchLabel ?? props.label ?? "Filter options"}
        aria-required={props.required ? "true" : undefined}
        aria-activedescendant={
          open() && activeIndex() >= 0
            ? `${id()}-option-${activeIndex()}`
            : undefined
        }
        disabled={disabled()}
        autofocus={props.autoFocus}
        placeholder={props.placeholder ?? (props.inlineLabel ? "Search…" : "Type to filter…")}
        value={open() ? query() : (selected()?.label ?? "")}
        onClick={openList}
        onInput={(event) => {
          setQuery(event.currentTarget.value);
          setActiveIndex(filtered().findIndex((option) => !option.disabled));
          setOpen(true);
          queueMicrotask(positionPopup);
        }}
        onBlur={(event) => {
          if (!popup?.contains(event.relatedTarget)) {
            setOpen(false);
            setActiveIndex(-1);
          }
        }}
        onKeyDown={onKeyDown}
      />
      </div>
      </div>
      <Show when={open()}>
        <Portal mount={popupMount()}>
          <div
            class={styles.popup}
            ref={(element) => {
              popup = element;
              queueMicrotask(positionPopup);
            }}
            style={popupStyle()}
          >
            <div
              id={`${id()}-listbox`}
              role="listbox"
              aria-label={props.label ?? "Options"}
              class={styles.options}
            >
              <Show
                when={filtered().length}
                fallback={<p class={styles.empty}>No matching options.</p>}
              >
                <For each={renderedGroups()}>
                  {(group) => (
                    <div
                      role={group.label ? "group" : undefined}
                      aria-label={group.label || undefined}
                    >
                      <Show when={group.label}>
                        <div class={styles.groupLabel}>{group.label}</div>
                      </Show>
                      <For each={group.options}>
                        {(option) => {
                          const index = () => filtered().indexOf(option);
                          return (
                            <ActionMenuItem
                              id={`${id()}-option-${index()}`}
                              role="option"
                              aria-selected={String(activeIndex() === index())}
                              data-option-index={index()}
                              data-active={
                                activeIndex() === index() ? "true" : undefined
                              }
                              disabled={option.disabled}
                              tabIndex={-1}
                              onMouseMove={() => {
                                if (!option.disabled) setActiveIndex(index());
                              }}
                              onMouseDown={(event) => event.preventDefault()}
                              onClick={() => choose(option)}
                            >
                              {option.label}
                            </ActionMenuItem>
                          );
                        }}
                      </For>
                    </div>
                  )}
                </For>
              </Show>
            </div>
          </div>
        </Portal>
      </Show>
    </div>
  );
}
