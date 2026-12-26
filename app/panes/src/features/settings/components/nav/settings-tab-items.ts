import {
  Books,
  Bug,
  DeviceMobile,
  CodeBlock,
  Globe,
  HardDrives,
  Keyboard,
  Pulse,
  PaintBrush,
  Robot,
  TerminalWindow,
  TreeStructure,
} from '@phosphor-icons/react'
import { isDesktopApp, isTauri } from '@/lib/native/tauri-runtime'
import type { SettingsTabItem } from '@/features/settings/components/nav/settings-tab-item'

const BROWSER_TAB: SettingsTabItem = { id: 'browser', label: 'Browser', icon: Globe }

const HOSTS_TAB: SettingsTabItem = { id: 'hosts', label: 'Hosts', icon: HardDrives }

const DEVICES_TAB: SettingsTabItem = { id: 'devices', label: 'Devices', icon: DeviceMobile }

const SHARED_TAB_ITEMS: SettingsTabItem[] = [
  { id: 'appearance', label: 'Appearance', icon: PaintBrush },
  { id: 'editor', label: 'Editor', icon: CodeBlock },
  { id: 'file-explorer', label: 'Files', icon: TreeStructure },
  { id: 'terminal', label: 'Terminal', icon: TerminalWindow },
  ...(isDesktopApp() ? [BROWSER_TAB] : []),
  { id: 'providers', label: 'Agents', icon: Robot },
  { id: 'extensions', label: 'Extensions', icon: Books },
  { id: 'active-sessions', label: 'Active sessions', icon: Pulse },
  { id: 'keybindings', label: 'Keybindings', icon: Keyboard },
]

export const SETTINGS_TAB_ITEMS: SettingsTabItem[] = [
  ...SHARED_TAB_ITEMS,
  ...(isTauri() ? [HOSTS_TAB, DEVICES_TAB] : []),
  ...(import.meta.env.DEV
    ? [{ id: 'developer' as SettingsTabItem['id'], label: 'Developer', icon: Bug }]
    : []),
]
