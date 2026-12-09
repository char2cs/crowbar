import { followTheme } from '@crowbar/pane-sdk'
import { useEffect } from 'react'
import { ChangesPanel } from '../components/changes-panel'
import '../components/changes.css'
import { useCompactBadges } from '../hooks/use-compact-badges'
import type { ChangesClient } from '../types/changes-client'

export function ChangesEntry({ client }: { client: ChangesClient }) {
  useEffect(() => followTheme(client), [client])
  const compact = useCompactBadges(client)
  return (
    <div className="ch-root">
      <ChangesPanel compact={compact} />
    </div>
  )
}
