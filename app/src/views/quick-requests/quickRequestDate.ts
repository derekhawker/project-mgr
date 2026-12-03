export function formatQuickRequestDate(timestamp, now = Date.now()) {
  const date = new Date(timestamp);
  const currentYear = new Date(now).getFullYear();
  const options = {
    month: "short",
    day: "numeric",
    ...(date.getFullYear() === currentYear ? {} : { year: "numeric" }),
  };

  return {
    dateTime: date.toISOString(),
    label: new Intl.DateTimeFormat(undefined, options).format(date),
  };
}
