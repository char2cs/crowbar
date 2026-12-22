import { useEffect, useState } from 'react'
import type { ChangesClient } from '@/changes/feed/changes-client'

const COMPACT_KEY = 'git.compactGitStatusBadges'

export function useCompactBadges(client: Pick<ChangesClient, 'onSettings'>): boolean {
  const [compact, setCompact] = useState(false)
  useEffect(() => client.onSettings((values) => setCompact(values[COMPACT_KEY] === true)), [client])
  return compact
}
