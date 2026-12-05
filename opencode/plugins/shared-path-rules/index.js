import { createHash } from "node:crypto";
import { Plugin } from "@opencode/plugin";
import { discoverRules, matchesPath, observedFilePaths } from "./rules.js";

export async function setup(ctx) {
  const directory = ctx.location.directory;
  const rules = await discoverRules(directory);
  const delivered = new Map();
  const queues = new Map();

  async function deliver(sessionID, candidates) {
    const prior = queues.get(sessionID) ?? Promise.resolve();
    const next = prior.catch(() => undefined).then(async () => {
      let sessionDelivered = delivered.get(sessionID);
      if (!sessionDelivered) delivered.set(sessionID, (sessionDelivered = new Set()));
      for (const rule of candidates) {
        if (sessionDelivered.has(rule.filePath)) continue;
        const id = `msg_shared_rules_${createHash("sha256").update(`${sessionID}\0${rule.filePath}`).digest("hex").slice(0, 32)}`;
        await ctx.session.synthetic({
          sessionID,
          id,
          text: `<system-message>\n<rule name="${rule.filePath.split(/[\\/]/).at(-1)}">\n${rule.content}\n</rule>\n</system-message>`,
          resume: false,
        });
        sessionDelivered.add(rule.filePath);
      }
    });
    queues.set(sessionID, next);
    try { await next; }
    finally { if (queues.get(sessionID) === next) queues.delete(sessionID); }
  }

  const promptRegistration = await ctx.session.hook("prompt", async ({ sessionID }) => {
    if (!sessionID) return;
    try { await deliver(sessionID, rules.filter((rule) => rule.globallyApplicable)); }
    catch { /* A failed synthetic admission is retried on a later dispatch. */ }
  });
  const toolRegistration = await ctx.tool.hook("execute.after", async ({ tool, sessionID, input, status, result }) => {
    if (!sessionID) return;
    const paths = observedFilePaths({ tool, input, status, result });
    if (!paths.length) return;
    try {
      await deliver(sessionID, rules.filter((rule) => !rule.globallyApplicable && paths.some((path) => matchesPath(rule, path, directory))));
    } catch { /* A failed synthetic admission is retried on a later observation. */ }
  });

  return async () => {
    await toolRegistration.dispose();
    await promptRegistration.dispose();
    delivered.clear();
  };
}

export default Plugin.define({ id: "project-mgr-shared-path-rules", setup });
