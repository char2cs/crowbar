import type { SettingsTab } from '@/features/window/stores/ui/settings-tab'
export interface SettingSearchRecord {
  id: string
  tab: SettingsTab
  section: string
  label: string
  description: string
  keywords?: string[]
}
