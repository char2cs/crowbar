import { useEffect, useEffectEvent, useMemo } from 'react'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { useBlockedDescriptors } from '@/features/settings/hooks/device/use-blocked-descriptors'
import { useDescriptorRemoval } from '@/features/settings/hooks/device/use-descriptor-removal'
import { useDefaultPermissionLevel } from '@/features/settings/hooks/provider/use-default-permission-level'
import { useProvidersSettings } from '@/features/settings/hooks/provider/use-providers-settings'
import type { RemovalTarget } from '@/features/settings/types/removal-target'
import {
  onNativeChromeIntent,
  setNativeAgentsSettings,
} from '@/features/window/native-chrome/native-chrome-bridge'
import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'

type IntentActions = Pick<
  ReturnType<typeof useProvidersSettings>,
  'toggle' | 'toggleTools' | 'reorder'
> & {
  change: ReturnType<typeof useDefaultPermissionLevel>['change']
  remove: (id: string) => void
}

function removalTarget(providers: AgentProvider[], id: string): RemovalTarget {
  return { id, name: providers.find((p) => p.id === id)?.displayName ?? id }
}

function applyIntent(intent: NativeChromeIntent, actions: IntentActions): void {
  switch (intent.type) {
    case 'toggleProvider':
      return actions.toggle({ id: intent.id, enabled: intent.enabled })
    case 'toggleProviderTools':
      return actions.toggleTools({ id: intent.id, enabled: intent.enabled })
    case 'reorderProviders':
      return actions.reorder(intent.ids)
    case 'removeProvider':
      return actions.remove(intent.id)
    case 'setDefaultPermission':
      actions.change(intent.level)
  }
}

export function NativeAgentsSettingsFeed({
  hostId,
  hostName,
}: {
  hostId: string
  hostName: string
}) {
  const { providers, status, toggle, toggleTools, reorder } = useProvidersSettings(hostId)
  const { level, change } = useDefaultPermissionLevel(hostId)
  const { blocked, recheck } = useBlockedDescriptors(hostId)
  const { remove, refusal } = useDescriptorRemoval({ hostId, hostName, onRemoved: recheck })

  const snapshot = useMemo(
    () => ({
      hostId,
      hostName,
      status,
      providers,
      permissionLevel: level,
      blockedDescriptors: blocked,
      refusal,
    }),
    [hostId, hostName, status, providers, level, blocked, refusal],
  )
  useEffect(() => {
    setNativeAgentsSettings(snapshot)
  }, [snapshot])

  const onIntent = useEffectEvent((intent: NativeChromeIntent) =>
    applyIntent(intent, {
      toggle,
      toggleTools,
      reorder,
      change,
      remove: (id) => void remove(removalTarget(providers, id)),
    }),
  )
  useEffect(() => onNativeChromeIntent(onIntent), [])
  return null
}
