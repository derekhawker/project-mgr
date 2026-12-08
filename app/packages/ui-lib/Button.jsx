import { splitProps } from "solid-js";
import { Icon } from "./Icon.jsx";
import styles from "./controls.module.css";

export function Button(props) {
  const [local, rest] = splitProps(props, [
    "variant",
    "class",
    "className",
    "children",
    "status",
  ]);
  return (
    <button
      type="button"
      {...rest}
      data-ui-variant={local.variant}
      class={`${styles.control} ${styles.button} ${styles[local.variant || "default"] || ""} ${local.class || local.className || ""}`}
    >
      {local.status === "error" || local.status === "warning" ? (
        <span role="img" aria-label={local.status === "error" ? "Error" : "Warning"} class={local.status === "error" ? styles.statusError : styles.statusWarning}>
          <Icon name={local.status === "error" ? "circleX" : "caution"} />
        </span>
      ) : null}
      {local.children}
    </button>
  );
}
