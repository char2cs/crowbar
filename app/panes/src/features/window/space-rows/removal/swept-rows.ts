import type { Levels } from '@/features/window/space-rows/removal/levels'
import { takesHungThreads } from '@/features/window/space-rows/removal/removal-rules'
import type { Takes } from '@/features/window/space-rows/removal/takes'
import type { RowFacts } from '@/features/window/space-rows/row-facts'

type Facts = ReadonlyMap<string, RowFacts>

export function takenBelow<T extends { id: string }>(
  levels: Levels<T>,
  facts: Facts,
  id: string,
  takes: Takes,
): T[] {
  return (levels.get(id) ?? []).flatMap((child) => {
    const held = facts.get(child.id)
    const goes = held !== undefined && takes(held, id)
    return goes ? [child, ...takenBelow(levels, facts, child.id, takes)] : []
  })
}

export function threadRemoval(levels: Levels<{ id: string }>, facts: Facts, id: string) {
  const taken = takenBelow(levels, facts, id, takesHungThreads).map((row) => row.id)
  const gone = new Set([id, ...taken])
  const keeps = [...gone].some((at) => levels.get(at)?.some((row) => !gone.has(row.id)))
  return { takes: taken.length > 0, keeps }
}
