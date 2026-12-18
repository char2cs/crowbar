import { addPluginListener, invoke, type PluginListener } from '@tauri-apps/api/core'
import { isTauri } from '@/lib/native/tauri-runtime'
import { IS_MOBILE } from '@/lib/bridge/platform'
import type { NativeChrome } from '@/features/window/native-chrome/types/chrome/native-chrome'
import type { NativeSidebar } from '@/features/window/native-chrome/types/screen/native-sidebar'
import type { NativeHostsSettings } from '@/features/window/native-chrome/types/screen/native-hosts-settings'
import type { NativeHostPicker } from '@/features/window/native-chrome/types/sheet/native-host-picker'
import type { NativeAgentsSettings } from '@/features/window/native-chrome/types/screen/native-agents-settings'
import type { NativeFiles } from '@/features/window/native-chrome/types/screen/native-files'
import type { NativeTabs } from '@/features/window/native-chrome/types/screen/native-tabs'
import type { NativeModelPicker } from '@/features/window/native-chrome/types/sheet/native-model-picker'
import type { NativePlusMenu } from '@/features/window/native-chrome/types/sheet/native-plus-menu'
import type { NativeAttachSheet } from '@/features/window/native-chrome/types/sheet/native-attach-sheet'
import type { NativeChromeIntent } from '@/features/window/native-chrome/types/chrome/native-chrome-intent'
import type { NativeJumpToLatest } from '@/features/window/native-chrome/types/control/native-jump-to-latest'

const PLUGIN = 'crowbar-chrome'

type ConfirmOptions = {
  title: string
  message: string
  confirmLabel: string
  cancelLabel: string
  destructive: boolean
}

export const hasNativeChrome = () => IS_MOBILE && isTauri()

export function setNativeChrome(model: Partial<NativeChrome>): void {
  if (!hasNativeChrome()) return
  void invoke(`plugin:${PLUGIN}|set_chrome`, model)
}

export function setNativeSidebar(sidebar: NativeSidebar): void {
  if (!hasNativeChrome()) return
  void invoke(`plugin:${PLUGIN}|set_sidebar`, sidebar)
}

export function setNativeAgentsSettings(settings: NativeAgentsSettings): void {
  if (!hasNativeChrome()) return
  void invoke(`plugin:${PLUGIN}|set_agents_settings`, settings)
}

export function setNativeHostsSettings(settings: NativeHostsSettings): void {
  if (!hasNativeChrome()) return
  void invoke(`plugin:${PLUGIN}|set_hosts_settings`, settings)
}

export function setNativeHostPicker(picker: NativeHostPicker): void {
  if (!hasNativeChrome()) return
  void invoke(`plugin:${PLUGIN}|set_host_picker`, picker)
}

export function setNativeFiles(files: NativeFiles): void {
  if (!hasNativeChrome()) return
  void invoke(`plugin:${PLUGIN}|set_files`, files)
}

export function setNativeTabs(tabs: NativeTabs): void {
  if (!hasNativeChrome()) return
  void invoke(`plugin:${PLUGIN}|set_tabs`, tabs)
}

export function setNativeModelPicker(picker: NativeModelPicker): void {
  if (!hasNativeChrome()) return
  void invoke(`plugin:${PLUGIN}|set_model_picker`, picker)
}

export function setNativePlusMenu(menu: NativePlusMenu): void {
  if (!hasNativeChrome()) return
  void invoke(`plugin:${PLUGIN}|set_plus_menu`, menu)
}

export function setNativeAttachSheet(sheet: NativeAttachSheet): void {
  if (!hasNativeChrome()) return
  void invoke(`plugin:${PLUGIN}|set_attach_sheet`, sheet)
}

export function setNativeJumpToLatest(state: NativeJumpToLatest): void {
  if (!hasNativeChrome()) return
  void invoke(`plugin:${PLUGIN}|set_jump_to_latest`, state)
}

export async function nativeConfirm(options: ConfirmOptions): Promise<boolean> {
  if (!hasNativeChrome()) return false
  const answer = await invoke<{ confirmed: boolean }>(`plugin:${PLUGIN}|confirm`, options)
  return answer.confirmed
}

export function onNativeChromeIntent(cb: (intent: NativeChromeIntent) => void): () => void {
  if (!hasNativeChrome()) return () => {}
  let listener: PluginListener | null = null
  let stopped = false
  void addPluginListener(PLUGIN, 'intent', cb).then((registered) => {
    if (stopped) return void registered.unregister()
    listener = registered
  })
  return () => {
    stopped = true
    void listener?.unregister()
  }
}
