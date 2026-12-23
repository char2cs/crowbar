import { useEffect, useState } from 'react'
import { ExtensionsSettings } from '@/features/settings/components/extensions/extensions-settings'
import type { ExtensionIntent } from '@/features/window/native-chrome/screen/settings/extension-intent'
import type { NativeExtensionsSettings } from '@/features/window/native-chrome/screen/settings/native-extensions-settings'
import { postToShell, receiveShellSnapshots } from '@/lib/shell/shell-page-bridge'

const send = (intent: ExtensionIntent) => postToShell('extensions', intent)

export function MobileExtensionsSettings() {
  const [snapshot, setSnapshot] = useState<NativeExtensionsSettings | null>(null)
  useEffect(() => receiveShellSnapshots<NativeExtensionsSettings>('extensions', setSnapshot), [])
  return <ExtensionsSettings snapshot={snapshot} send={send} />
}
