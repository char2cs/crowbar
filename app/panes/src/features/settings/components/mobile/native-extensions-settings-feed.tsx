import { useEffect, useEffectEvent } from 'react'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { useHostExtensions } from '@/features/settings/lib/extensions/use-host-extensions'
import {
  onNativeChromeIntent,
  setNativeExtensionsSettings,
} from '@/features/window/native-chrome/native-chrome-bridge'
import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'

export function NativeExtensionsSettingsFeed({
  hostId,
  hostName,
}: {
  hostId: string
  hostName: string
}) {
  const remoteName = hostId === LOCAL_HOST.id ? undefined : hostName
  const { status, extensions, change } = useHostExtensions(hostId, remoteName)

  useEffect(() => {
    setNativeExtensionsSettings({ hostId, hostName, status, extensions })
  }, [hostId, hostName, status, extensions])

  const onIntent = useEffectEvent((intent: NativeChromeIntent) => {
    switch (intent.type) {
      case 'setExtensionEnabled':
        change({ id: intent.id, enabled: intent.enabled })
        return
      case 'approveGrant':
        change({ id: intent.extension, capability: intent.capability, approved: true })
        return
      case 'revokeGrant':
        change({ id: intent.extension, capability: intent.capability, approved: false })
        return
    }
  })
  useEffect(() => onNativeChromeIntent(onIntent), [])
  return null
}
