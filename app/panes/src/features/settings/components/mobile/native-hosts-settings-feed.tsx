import { useEffect, useEffectEvent } from 'react'
import { useUIState } from '@/features/window/stores/ui/ui-state-store'
import { useNativeHostsSnapshot } from '@/features/hosts/hooks/use-native-hosts-snapshot'
import {
  onNativeChromeIntent,
  setNativeHostsSettings,
} from '@/features/window/native-chrome/native-chrome-bridge'
import type { NativeChromeIntent } from '@/features/window/native-chrome/types/chrome/native-chrome-intent'

export function NativeHostsSettingsFeed({ shownHost }: { shownHost: string | null }) {
  const { snapshot, revoke } = useNativeHostsSnapshot(shownHost)

  useEffect(() => {
    setNativeHostsSettings(snapshot)
  }, [snapshot])

  const onIntent = useEffectEvent((intent: NativeChromeIntent) => {
    if (intent.type === 'revokeHost' && !useUIState.getState().isHostPickerOpen) revoke(intent.id)
  })
  useEffect(() => onNativeChromeIntent(onIntent), [])
  return null
}
