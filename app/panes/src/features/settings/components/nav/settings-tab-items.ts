import {
  Books,
  Bug,
  CodeBlock,
  Keyboard,
  Pulse,
  PaintBrush,
  Robot,
  TerminalWindow,
  TreeStructure,
} from '@phosphor-icons/react'
import type { SettingsTabItem } from '@/features/settings/components/nav/settings-tab-item'

export const SETTINGS_TAB_ITEMS: SettingsTabItem[] = [
  { id: 'appearance', label: 'Appearance', icon: PaintBrush },
  { id: 'editor', label: 'Editor', icon: CodeBlock },
  { id: 'file-explorer', label: 'Files', icon: TreeStructure },
  { id: 'terminal', label: 'Terminal', icon: TerminalWindow },
  { id: 'providers', label: 'Agents', icon: Robot },
  { id: 'extensions', label: 'Extensions', icon: Books },
  { id: 'active-sessions', label: 'Active sessions', icon: Pulse },
  { id: 'keybindings', label: 'Keybindings', icon: Keyboard },
  ...(import.meta.env.DEV
    ? [{ id: 'developer' as SettingsTabItem['id'], label: 'Developer', icon: Bug }]
    : []),
]
