import { quickRequestTitle } from "./quickRequestTitle.ts";

export function filterQuickRequests(records, rawQuery) {
  const query = rawQuery.trim().toLocaleLowerCase();
  if (!query) return records;
  return records.filter((record) =>
    quickRequestTitle(record).toLocaleLowerCase().includes(query),
  );
}
