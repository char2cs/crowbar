import type { RetentionEntry } from '@/features/workspace/types/retention/retention-entry'
import type { RetentionPlan } from '@/features/workspace/types/retention/retention-plan'

export function planRetention(entries: RetentionEntry[], activeWsId: string | null): RetentionPlan {
  const retain: string[] = []
  const evict: string[] = []
  for (const entry of entries) {
    const keep = entry.wsId === activeWsId || entry.hasViewChat
    const target = keep ? retain : evict
    target.push(entry.wsId)
  }
  return { retain, evict }
}
