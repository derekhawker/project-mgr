/** Subscribe before dispatch so even the first tool update belongs to this run. */
export async function withProposalProgress(listen, run, onProgress, signal) {
  const requestId = crypto.randomUUID();
  let active = true;
  const unlisten = await listen("ticket-proposal-progress", (event) => {
    if (active && !signal?.aborted && event.payload?.requestId === requestId)
      onProgress?.(event.payload);
  });
  const cleanup = () => {
    if (!active) return;
    active = false;
    unlisten();
  };
  signal?.addEventListener("abort", cleanup, { once: true });
  try {
    if (signal?.aborted) throw new Error("Proposal cancelled.");
    return await run(requestId);
  } finally {
    signal?.removeEventListener("abort", cleanup);
    cleanup();
  }
}
