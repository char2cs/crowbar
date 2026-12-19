import { useEffect, useState } from 'react'
<<<<<<< HEAD:app/panes/src/features/settings/components/mobile/mobile-agents-settings.tsx
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import { PermissionLevelRow } from '@/features/settings/components/tabs/chat/permission-level-row'
import { ProvidersSettingsView } from '@/features/settings/components/tabs/provider/providers-settings-view'
import type { NativeAgentsSettings } from '@/features/window/native-chrome/types/screen/native-agents-settings'
import type { PageIntent } from '@/features/window/native-chrome/types/chrome/page-intent'
import { postToShell, receiveShellSnapshots } from '@/lib/bridge/shell-page-bridge'
=======
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import { PermissionLevelRow } from '@/features/settings/components/tabs/chat/permission-level-row'
import { ProvidersSettingsView } from '@/features/settings/components/tabs/provider/providers-settings-view'
import type { NativeAgentsSettings } from '@/features/window/native-chrome/types/screen/native-agents-settings'
import type { PageIntent } from '@/features/window/native-chrome/types/chrome/page-intent'
import { postToShell, receiveShellSnapshots } from '@/lib/bridge/shell-page-bridge'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/settings/components/mobile-agents-settings.tsx

const send = (intent: PageIntent) => postToShell('agents', intent)
const setLevel = (level: PermissionLevel | null) => {
  if (level) send({ type: 'setDefaultPermission', level })
}

export function MobileAgentsSettings() {
  const [snapshot, setSnapshot] = useState<NativeAgentsSettings | null>(null)
  useEffect(() => receiveShellSnapshots<NativeAgentsSettings>('agents', setSnapshot), [])
  return (
    <ProvidersSettingsView
      providers={snapshot?.providers ?? []}
      status={snapshot?.status ?? 'loading'}
      onToggle={({ id, enabled }) => send({ type: 'toggleProvider', id, enabled })}
      onToggleTools={({ id, enabled }) => send({ type: 'toggleProviderTools', id, enabled })}
      onReorder={(ids) => send({ type: 'reorderProviders', ids })}
      permission={
        snapshot && <PermissionLevelRow level={snapshot.permissionLevel} onChange={setLevel} />
      }
    />
  )
}
