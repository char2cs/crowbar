import type { SettingsTab } from '@/features/window/stores/settings-tab'
interface PhoneSettingsPage {
  id: SettingsTab
  label: string
  icon: string
}

export const PHONE_SETTINGS_PAGES: PhoneSettingsPage[] = [
  { id: 'hosts', label: 'Hosts', icon: 'HardDrives' },
  { id: 'providers', label: 'Agents', icon: 'Robot' },
  { id: 'extensions', label: 'Extensions', icon: 'PuzzlePiece' },
  { id: 'terminal', label: 'Terminal', icon: 'TerminalWindow' },
  { id: 'appearance', label: 'Fonts & display', icon: 'PaintBrush' },
]
