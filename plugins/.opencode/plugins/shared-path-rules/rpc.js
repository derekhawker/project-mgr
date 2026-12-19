import { Rpc } from "@opencode/plugin/rpc";

export const id = "project-mgr-shared-path-rules";
export const control = Rpc.define({
  id,
  methods: {},
  events: {
    loaded: {
      schema: {
        type: "object",
        properties: {
          sessionID: { type: "string" },
          rule: { type: "string" },
        },
        required: ["sessionID", "rule"],
        additionalProperties: false,
      },
    },
  },
});
