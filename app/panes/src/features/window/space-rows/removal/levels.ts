interface Placed {
  id: string
  parentId: string | null
}

export type Levels<T> = ReadonlyMap<string | null, readonly T[]>

export function levelsOf<T extends Placed>(rows: readonly T[]): Levels<T> {
  const levels = new Map<string | null, T[]>()
  for (const row of rows) levels.set(row.parentId, [...(levels.get(row.parentId) ?? []), row])
  return levels
}
