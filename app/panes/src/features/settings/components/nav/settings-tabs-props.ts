import type { SettingsTabItem } from '@/features/settings/components/nav/settings-tab-item'
import type { SettingsTab } from '@/features/window/stores/ui/settings-tab'

export interface SettingsTabsProps {
  tabs: SettingsTabItem[]
  activeTab: SettingsTab
  onTabChange(tab: SettingsTab): void
}
