export function pathsToCommit(
  uncommitted: readonly string[],
  skipped: ReadonlySet<string>,
): string[] {
  return uncommitted.filter((path) => !skipped.has(path))
}
