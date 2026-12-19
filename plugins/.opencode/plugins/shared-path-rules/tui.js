import { Plugin } from "@opencode/plugin/tui";
import { control, id } from "./rpc.js";

export function setup(context) {
  const unsubscribe = context.client.rpc(control).events.on("loaded", (event) => {
    const route = context.ui.router.current();
    if (route.type !== "session" || route.sessionID !== event.data.sessionID) return;
    const location = context.data.session.get(route.sessionID)?.location;
    if (!location || location.directory !== event.location.directory ||
        location.workspaceID !== event.location.workspaceID) return;
    context.ui.toast.show({ title: "Rule loaded", message: event.data.rule });
  });
  return () => unsubscribe();
}

export default Plugin.define({ id, setup });
