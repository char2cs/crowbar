import { addPluginListener, invoke, type PluginListener } from '@tauri-apps/api/core'
import { isTauri } from '@/lib/native/tauri-runtime'
import { IS_MOBILE } from '@/lib/shell/platform'
import type { NativeChrome } from '@/features/window/native-chrome/chrome/native-chrome'
import type { NativeSidebar } from '@/features/window/native-chrome/screen/native-sidebar'
import type { NativeHostsSettings } from '@/features/window/native-chrome/screen/settings/native-hosts-settings'
import type { NativeHostPicker } from '@/features/window/native-chrome/sheet/native-host-picker'
import type { NativeAgentsSettings } from '@/features/window/native-chrome/screen/settings/native-agents-settings'
import type { NativeExtensionsSettings } from '@/features/window/native-chrome/screen/settings/native-extensions-settings'
import type { NativeFiles } from '@/features/window/native-chrome/screen/native-files'
import type { NativeTabs } from '@/features/window/native-chrome/screen/native-tabs'
import type { NativeModelPicker } from '@/features/window/native-chrome/sheet/native-model-picker'
import type { NativePlusMenu } from '@/features/window/native-chrome/sheet/native-plus-menu'
import type { NativeAttachSheet } from '@/features/window/native-chrome/sheet/native-attach-sheet'
import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'
import type { NativeJumpToLatest } from '@/features/window/native-chrome/native-jump-to-latest'

const PLUGIN = 'crowbar-chrome'

type ConfirmOptions = {
  title: string
  message: string
  confirmLabel: string
  cancelLabel: string
  destructive: boolean
}

type PromptOptions = {
  title: string
  message: string | null
  value: string
  placeholder: string
  confirmLabel: string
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

export function setNativeExtensionsSettings(settings: NativeExtensionsSettings): void {
  if (!hasNativeChrome()) return
  void invoke(`plugin:${PLUGIN}|set_extensions_settings`, settings)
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

export async function nativePrompt(options: PromptOptions): Promise<string | null> {
  if (!hasNativeChrome()) return null
  const answer = await invoke<{ value: string | null }>(`plugin:${PLUGIN}|prompt`, options)
  return answer.value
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
