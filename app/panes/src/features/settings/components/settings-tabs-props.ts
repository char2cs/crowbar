import type { SettingsTabItem } from '@/features/settings/components/settings-tab-item'
import type { SettingsTab } from '@/features/window/stores/ui-state-store'

export interface SettingsTabsProps {
  tabs: SettingsTabItem[]
  activeTab: SettingsTab
  onTabChange(tab: SettingsTab): void
}
