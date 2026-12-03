const GENERIC_TITLE = /^Quick Request(?: \d+)?$/u;

export function quickRequestTitle(record) {
  const storedTitle = record.task.name?.trim();
  if (storedTitle && !GENERIC_TITLE.test(storedTitle)) return storedTitle;

  const prompt = record.prompt?.trim().replace(/\s+/gu, " ");
  if (!prompt) return storedTitle || "Quick Request";
  return prompt.split(" ").slice(0, 14).join(" ");
}
