import { useEffect, useState } from 'react'
import type { PermissionLevel } from '@/core/entities/wire/chat/permission-level'
import { DescriptorChecks } from '@/features/agent/pane/frame/descriptor-status'
import { PermissionLevelRow } from '@/features/settings/components/tabs/chat/permission-level-row'
import { ProvidersSettingsView } from '@/features/settings/components/tabs/provider/providers-settings-view'
import type { NativeAgentsSettings } from '@/features/window/native-chrome/screen/settings/native-agents-settings'
import type { PageIntent } from '@/features/window/native-chrome/chrome/page-intent'
import { postToShell, receiveShellSnapshots } from '@/lib/shell/shell-page-bridge'

const send = (intent: PageIntent) => postToShell('agents', intent)
const setLevel = (level: PermissionLevel | null) => {
  if (level) send({ type: 'setDefaultPermission', level })
}

const removeProvider = ({ id }: { id: string }) => send({ type: 'removeProvider', id })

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
      onRemove={removeProvider}
      permission={
        snapshot && <PermissionLevelRow level={snapshot.permissionLevel} onChange={setLevel} />
      }
      descriptor={
        snapshot?.refusal && (
          <p
            role="alert"
            className="ui-font ui-text-sm px-4 py-2 text-destructive-foreground dark:text-destructive"
          >
            {snapshot.refusal}
          </p>
        )
      }
      footer={
        snapshot &&
        snapshot.blockedDescriptors.length > 0 && (
          <DescriptorChecks reports={snapshot.blockedDescriptors} onRemove={removeProvider} />
        )
      }
    />
  )
}
