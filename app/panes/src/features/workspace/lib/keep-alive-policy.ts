import type { RetentionEntry } from '@/features/workspace/types/retention-entry'
import type { RetentionPlan } from '@/features/workspace/types/retention-plan'

export function planRetention(entries: RetentionEntry[], activeWsId: string | null): RetentionPlan {
  const retain: string[] = []
  const evict: string[] = []
  for (const entry of entries) {
    const keep = entry.wsId === activeWsId || entry.hasViewChat
    ;(keep ? retain : evict).push(entry.wsId)
  }
  return { retain, evict }
}
