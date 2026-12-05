import { Button, Icon, IconButton } from "@ui-lib";
import { For } from "solid-js";
import { DISPLAY_REVIEW_LAYERS } from "./reviewLayers.ts";

export function ReviewLayerNavigator(props) {
  return (
    <section class="change-review-layers" aria-label="Review layers">
      <For each={DISPLAY_REVIEW_LAYERS}>
        {(layer) => {
          const count = () => props.layerCounts()[layer.id] || 0;
          const expanded = () => props.expandedLayers().includes(layer.id);
          return (
            <section class="change-review-layer-group">
              <div class="change-review-layer-heading">
                <Button
                  class="change-review-layer-select"
                  aria-label={`Select ${layer.label} layer (${count()} files)`}
                  aria-pressed={props.selectedLayers().includes(layer.id)}
                  disabled={count() === 0}
                  onClick={(event) => props.onSelect(layer.id, event.shiftKey)}
                >
                  <span>{layer.label}</span>
                  <span class="change-review-layer-count">{count()}</span>
                </Button>
                <IconButton
                  class="change-review-layer-disclosure"
                  label={`${expanded() ? "Collapse" : "Expand"} ${layer.label} files`}
                  aria-expanded={expanded()}
                  disabled={count() === 0}
                  onClick={() => props.onToggleExpanded(layer.id)}
                >
                  <Icon
                    name="chevron"
                    class={`change-review-layer-chevron ${expanded() ? "is-expanded" : ""}`}
                  />
                </IconButton>
              </div>
              {expanded() && count() > 0
                ? props.renderLayerFiles(layer.id)
                : null}
            </section>
          );
        }}
      </For>
    </section>
  );
}
