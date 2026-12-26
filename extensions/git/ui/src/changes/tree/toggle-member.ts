export function toggleMember(members: ReadonlySet<string>, value: string): Set<string> {
  const next = new Set(members)
  if (!next.delete(value)) next.add(value)
  return next
}
