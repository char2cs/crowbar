import { filterSettingsTabsBySearch } from '@/features/settings/lib/search/settings-tab-visibility'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import type { SettingsTabItem } from '@/features/settings/components/nav/settings-tab-item'

export function useVisibleSettingsTabs(tabs: SettingsTabItem[]): SettingsTabItem[] {
  const searchQuery = useSettingsStore((state) => state.search.query)
  const searchResults = useSettingsStore((state) => state.search.results)
  const matchingTabs = searchQuery ? new Set(searchResults.map((result) => result.tab)) : null
  return filterSettingsTabsBySearch(tabs, matchingTabs)
}
