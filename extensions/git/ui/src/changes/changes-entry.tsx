import { followTheme } from '@crowbar/pane-sdk'
import { useEffect } from 'react'
import { ChangesPanel } from '@/changes/panel/changes-panel'
import '@/changes/panel/changes.css'
import { useCompactBadges } from './use-compact-badges'
import type { ChangesClient } from '@/changes/feed/changes-client'

export function ChangesEntry({ client }: { client: ChangesClient }) {
  useEffect(() => followTheme(client), [client])
  const compact = useCompactBadges(client)
  return (
    <div className="ch-root">
      <ChangesPanel compact={compact} />
    </div>
  )
}
