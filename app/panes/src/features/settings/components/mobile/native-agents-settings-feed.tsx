import { useEffect, useEffectEvent } from 'react'
import { useDefaultPermissionLevel } from '@/features/settings/hooks/provider/use-default-permission-level'
import { useProvidersSettings } from '@/features/settings/hooks/provider/use-providers-settings'
import {
  onNativeChromeIntent,
  setNativeAgentsSettings,
} from '@/features/window/native-chrome/native-chrome-bridge'
import type { NativeChromeIntent } from '@/features/window/native-chrome/types/chrome/native-chrome-intent'

export function NativeAgentsSettingsFeed({
  hostId,
  hostName,
}: {
  hostId: string
  hostName: string
}) {
  const { providers, status, toggle, toggleTools, reorder } = useProvidersSettings(hostId)
  const { level, change } = useDefaultPermissionLevel(hostId)

  useEffect(() => {
    setNativeAgentsSettings({ hostId, hostName, status, providers, permissionLevel: level })
  }, [hostId, hostName, status, providers, level])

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
      case 'setDefaultPermission':
        change(intent.level)
        return
    }
  })
  useEffect(() => onNativeChromeIntent(onIntent), [])
  return null
}
