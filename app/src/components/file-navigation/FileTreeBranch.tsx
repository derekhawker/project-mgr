import { For, Show } from "solid-js";
import { TreeFolder } from "../TreeFolder.tsx";
import styles from "./FileTree.module.css";

export function FileTreeBranch(props) {
  const onContextKey = (event, handler) => {
    if (event.key !== "ContextMenu" && !(event.shiftKey && event.key === "F10"))
      return;
    event.preventDefault();
    const rect = event.currentTarget.getBoundingClientRect();
    handler?.({
      preventDefault() {},
      currentTarget: event.currentTarget,
      clientX: rect.left,
      clientY: rect.bottom,
    });
  };
  return (
    <ul class={styles.list}>
      <For each={props.nodes}>
        {(node) => (
          <li>
            <Show
              when={node.children}
              fallback={
                <button
                  type="button"
                  class={styles.file}
                  title={node.file?.path}
                  aria-current={
                    props.isSelected?.(node.file) ? "true" : undefined
                  }
                  onClick={() => props.onSelect(node.file)}
                  onContextMenu={(event) =>
                    props.onFileContextMenu?.(event, node.file)
                  }
                  onKeyDown={(event) =>
                    onContextKey(event, (contextEvent) =>
                      props.onFileContextMenu?.(contextEvent, node.file),
                    )
                  }
                >
                  {props.renderFile
                    ? props.renderFile(node.file, node.name)
                    : node.name}
                </button>
              }
            >
              <TreeFolder
                node={node}
                label={node.name}
                onContextMenu={(event) =>
                  props.onFolderContextMenu?.(event, node.path)
                }
                onKeyDown={(event) =>
                  onContextKey(event, (contextEvent) =>
                    props.onFolderContextMenu?.(contextEvent, node.path),
                  )
                }
              >
                <FileTreeBranch
                  nodes={node.children}
                  onSelect={props.onSelect}
                  isSelected={props.isSelected}
                  renderFile={props.renderFile}
                  onFileContextMenu={props.onFileContextMenu}
                  onFolderContextMenu={props.onFolderContextMenu}
                />
              </TreeFolder>
            </Show>
          </li>
        )}
      </For>
    </ul>
  );
}
