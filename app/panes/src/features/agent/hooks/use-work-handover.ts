import { useCallback, useState } from 'react'
import type { DisplayRow } from '@/features/agent/transcript/lib/layout/display-row'

export function useWorkHandover(rows: DisplayRow[]) {
  const last = rows.at(-1)
  const live = last?.open ? last.id : undefined
  const [seen, setSeen] = useState<{ live?: string; id?: string }>({ live })
  if (seen.live !== live) setSeen({ live, id: seen.live ?? seen.id })
  const settle = useCallback(() => setSeen((was) => ({ live: was.live })), [])
  return { id: seen.id, settle }
}
