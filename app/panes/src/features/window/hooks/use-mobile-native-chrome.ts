import { useEffect, useMemo } from 'react'
import { useShallow } from 'zustand/react/shallow'
import type { UiState } from '@/features/window/stores/ui-state'
import {
  onNativeChromeIntent,
  setNativeChrome,
} from '@/features/window/native-chrome/native-chrome-bridge'
import type { ChromeButton } from '@/features/window/native-chrome/chrome/chrome-button'
import type { ChromeHeaders } from '@/features/window/native-chrome/chrome/chrome-headers'
import type { ChromeReveal } from '@/features/window/native-chrome/chrome/chrome-reveal'
import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'
import { useMobileScreenStore } from '@/features/window/stores/viewport/mobile-screen-store'
import { DEFAULT_SETTINGS_TAB, useUIState } from '@/features/window/stores/ui-state-store'
import { useSurfaceThemeColor } from '@/features/window/hooks/use-surface-theme-color'
import { useThemeVersion } from '@/features/editor/palette/use-theme-version'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { useHostDotState } from '@/features/hosts/hooks/use-host-status'
import { hostPlace } from '@/features/hosts/lib/placement/host-place'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { type HostDotState } from '@/features/hosts/types/runtime/host-dot-state'
import type { ThemeMode } from '@/features/settings/types/theme-mode'
import { readNativePalette } from '@/lib/native/native-palette'
import { themeRegistry } from '@/extensions/theme-registry'
import { PHONE_SETTINGS_PAGES } from '@/features/settings/lib/shell/phone-settings-pages'

interface Workspaces {
  shownHost: string | null
  ide: boolean
}

const IDE_SCREEN = 'ide'

const CHAT_LIST: ChromeButton = {
  id: 'chat-list',
  icon: 'SidebarToggle',
  side: 'leading',
  label: 'Open chat list',
  enabled: true,
}
const IDE: ChromeButton = {
  id: IDE_SCREEN,
  icon: 'Code',
  side: 'trailing',
  label: 'Open IDE',
  enabled: true,
}
const FILES: ChromeButton = {
  id: 'files',
  icon: 'FolderSimple',
  side: 'trailing',
  label: 'Files',
  enabled: true,
  intent: 'openFiles',
}
const BACK: ChromeButton = {
  id: 'back',
  icon: 'CaretLeft',
  side: 'leading',
  label: 'Back',
  enabled: true,
}

function handleTap(id: string) {
  const screens = useMobileScreenStore.getState()
  if (id === CHAT_LIST.id) screens.setChatListOpen(true)
  if (id === BACK.id) screens.back()
  if (id === IDE.id) screens.open(IDE_SCREEN)
}

function closeIde() {
  const screens = useMobileScreenStore.getState()
  screens.setFilesOpen(false)
  screens.back()
}

function applyIntent(intent: NativeChromeIntent) {
  const screens = useMobileScreenStore.getState()
  switch (intent.type) {
    case 'tap':
      return handleTap(intent.id)
    case 'openChatList':
      return screens.setChatListOpen(true)
    case 'closeChatList':
      return screens.setChatListOpen(false)
    case 'openIde':
      return screens.open(IDE_SCREEN)
    case 'closeIde':
      return closeIde()
    case 'openFiles':
      return screens.setFilesOpen(true)
    case 'closeFiles':
      return screens.setFilesOpen(false)
    case 'setThemeMode':
      return useSettingsStore.getState().updateSetting('themeMode', intent.mode)
    case 'setTheme':
      return useSettingsStore.getState().updateSetting('theme', intent.id)
    case 'closeSettings':
      return useUIState.getState().setIsSettingsDialogVisible(false)
  }
}

function handleIntent(intent: NativeChromeIntent) {
  applyIntent(intent)
  if ('seq' in intent && intent.seq !== undefined) {
    useMobileScreenStore.getState().acknowledge(intent.seq)
  }
}

interface ChromeInputs {
  screen: string
  listOpen: boolean
  filesOpen: boolean
  ack: number
  settingsOpen: boolean
  settingsTab: string
  ide: boolean
  shownHost: string | null
  hostStatus: HostDotState
  appearance: ThemeMode
  theme: string
  themeVersion: number
}

function chromeReveal({
  screen,
  filesOpen,
  listOpen,
}: Pick<ChromeInputs, 'screen' | 'filesOpen' | 'listOpen'>): ChromeReveal {
  if (screen === IDE_SCREEN) return filesOpen ? 'files' : IDE_SCREEN
  return listOpen ? 'chatList' : 'none'
}

function chromeHeaders({ settingsOpen, ide }: ChromeInputs): ChromeHeaders {
  return {
    chat: settingsOpen ? [] : [CHAT_LIST, { ...IDE, enabled: ide }],
    ide: [BACK, FILES],
  }
}

function nativeSettings({
  settingsOpen,
  settingsTab,
  theme,
}: Pick<ChromeInputs, 'settingsOpen' | 'settingsTab' | 'theme'>) {
  return {
    open: settingsOpen,
    page: settingsTab === DEFAULT_SETTINGS_TAB ? undefined : settingsTab,
    theme,
    themes: themeRegistry.getAllThemes().map(({ id, name }) => ({ id, name })),
    pages: PHONE_SETTINGS_PAGES,
  }
}

function brandGround() {
  return getComputedStyle(document.documentElement).getPropertyValue('--brand-ground').trim()
}

function pushNativeChrome(inputs: ChromeInputs) {
  setNativeChrome({
    headers: chromeHeaders(inputs),
    reveal: chromeReveal(inputs),
    ack: inputs.ack,
    settings: nativeSettings(inputs),
    hostPlace: hostPlace(inputs.shownHost ?? LOCAL_HOST.id),
    hostStatus: inputs.hostStatus,
    appearance: inputs.appearance,
    brandGround: brandGround(),
    palette: readNativePalette(),
  })
}

function bindNativeChromeIntents() {
  const stop = onNativeChromeIntent(handleIntent)
  return () => {
    stop()
    setNativeChrome({})
  }
}

function settingsSheetOf(s: UiState) {
  return { settingsOpen: s.isSettingsOpen, settingsTab: s.settingsInitialTab }
}

function useChromeInputs({ ide, shownHost }: Workspaces): ChromeInputs {
  const screen = useMobileScreenStore((s) => s.screen)
  const listOpen = useMobileScreenStore((s) => s.chatListOpen)
  const filesOpen = useMobileScreenStore((s) => s.filesOpen)
  const ack = useMobileScreenStore((s) => s.ack)
  const sheet = useUIState(useShallow(settingsSheetOf))
  const appearance = useSettingsStore((s) => s.settings.themeMode)
  const theme = useSettingsStore((s) => s.settings.theme)
  const hostStatus = useHostDotState(shownHost ?? LOCAL_HOST.id)
  const themeVersion = useThemeVersion()

  return useMemo(
    () => ({
      screen,
      listOpen,
      filesOpen,
      ack,
      ...sheet,
      ide,
      shownHost,
      hostStatus,
      appearance,
      theme,
      themeVersion,
    }),
    [
      screen,
      listOpen,
      filesOpen,
      ack,
      sheet,
      ide,
      shownHost,
      hostStatus,
      appearance,
      theme,
      themeVersion,
    ],
  )
}

export function useMobileNativeChrome(workspaces: Workspaces) {
  const inputs = useChromeInputs(workspaces)
  useSurfaceThemeColor()
  useEffect(() => pushNativeChrome(inputs), [inputs])
  useEffect(bindNativeChromeIntents, [])
}
