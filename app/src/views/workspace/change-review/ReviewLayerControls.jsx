import { Button, Checkbox } from "@ui-lib";
import { For } from "solid-js";
import { ALL_REVIEW_LAYER_IDS, REVIEW_LAYERS } from "./reviewLayers.js";

export function ReviewLayerControls(props) {
  return (
    <fieldset class="change-review-layers" aria-label="Visible change layers">
      <legend>Layers</legend>
      <For each={REVIEW_LAYERS}>
        {(layer) => (
          <label>
            <Checkbox
              checked={props.visibleLayers().includes(layer.id)}
              aria-label={`Show ${layer.label} layer`}
              onChange={(event) =>
                props.onToggle(layer.id, event.currentTarget.checked)
              }
            />
            {layer.label}
          </label>
        )}
      </For>
      <Button onClick={() => props.onChange(ALL_REVIEW_LAYER_IDS)}>
        Show all
      </Button>
    </fieldset>
  );
}
