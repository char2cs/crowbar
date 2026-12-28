import { useEffect, useEffectEvent } from 'react'
import { useBlockedDescriptors } from '@/features/settings/hooks/device/use-blocked-descriptors'
import { useDescriptorRemoval } from '@/features/settings/hooks/device/use-descriptor-removal'
import { useDefaultPermissionLevel } from '@/features/settings/hooks/provider/use-default-permission-level'
import { useProvidersSettings } from '@/features/settings/hooks/provider/use-providers-settings'
import {
  onNativeChromeIntent,
  setNativeAgentsSettings,
} from '@/features/window/native-chrome/native-chrome-bridge'
import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'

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

  useEffect(() => {
    setNativeAgentsSettings({
      hostId,
      hostName,
      status,
      providers,
      permissionLevel: level,
      blockedDescriptors: blocked,
      refusal,
    })
  }, [hostId, hostName, status, providers, level, blocked, refusal])

  const onIntent = useEffectEvent((intent: NativeChromeIntent) => {
    switch (intent.type) {
      case 'toggleProvider':
        toggle({ id: intent.id, enabled: intent.enabled })
        return
      case 'toggleProviderTools':
        toggleTools({ id: intent.id, enabled: intent.enabled })
        return
      case 'reorderProviders':
        reorder(intent.ids)
        return
      case 'removeProvider': {
        const name = providers.find((p) => p.id === intent.id)?.displayName ?? intent.id
        void remove({ id: intent.id, name })
        return
      }
      case 'setDefaultPermission':
        change(intent.level)
        return
    }
  })
  useEffect(() => onNativeChromeIntent(onIntent), [])
  return null
}
