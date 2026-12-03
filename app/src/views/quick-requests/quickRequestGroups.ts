const DAY_MS = 24 * 60 * 60 * 1000;
const GROUP_LABELS = ["Last 48 hours", "Last 7 days", "Older"];

export function groupQuickRequests(records, now = Date.now()) {
  const groups = GROUP_LABELS.map((label) => ({ label, records: [] }));
  const ordered = [...records].sort(
    (left, right) => quickRequestCreatedAt(right) - quickRequestCreatedAt(left),
  );

  for (const record of ordered) {
    const age = now - quickRequestCreatedAt(record);
    const index = age <= 2 * DAY_MS ? 0 : age <= 7 * DAY_MS ? 1 : 2;
    groups[index].records.push(record);
  }

  return groups;
}

function quickRequestCreatedAt(record) {
  return record.task.quickRequest?.createdAt ?? record.task.createdAt;
}
