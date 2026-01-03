export function timeAgo(unix: number): string {
  const diff = Date.now() / 1000 - unix;
  const units = [
    [31536000, "year"],
    [2592000, "month"],
    [604800, "week"],
    [86400, "day"],
    [3600, "hour"],
    [60, "minute"],
    [1, "second"],
  ] as const;
  for (const [sec, name] of units) {
    if (diff >= sec) {
      const val = Math.floor(diff / sec);
      return `${val} ${name}${val > 1 ? "s" : ""} ago`;
    }
  }
  return "just now";
}
