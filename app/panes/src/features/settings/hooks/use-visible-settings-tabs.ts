import { useEffect } from 'react'
import { filterSettingsTabsBySearch } from '@/features/settings/lib/search/settings-tab-visibility'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { STATUS_IDLE } from '@/features/settings/types/agent-providers-status'
import type { SettingsTabItem } from '@/features/settings/components/nav/settings-tab-item'
import type { SettingsTab } from '@/features/window/stores/settings-tab'
import { matchesSearchQuery } from '@/lib/search/search-match'

const AGENTS_TAB: SettingsTab = 'providers'

function useNamesAnAgent(searchQuery: string): boolean {
  useEffect(() => {
    const { status, loadLocal } = useAgentProvidersStore.getState()
    if (searchQuery && status === STATUS_IDLE) void loadLocal()
  }, [searchQuery])
  return useAgentProvidersStore((state) =>
    state.providers.some((agent) => matchesSearchQuery(searchQuery, [agent.displayName])),
  )
}

export function useVisibleSettingsTabs(tabs: SettingsTabItem[]): SettingsTabItem[] {
  const searchQuery = useSettingsStore((state) => state.search.query)
  const searchResults = useSettingsStore((state) => state.search.results)
  const namesAnAgent = useNamesAnAgent(searchQuery)
  if (!searchQuery) return tabs

  const matchingTabs = new Set(searchResults.map((result) => result.tab))
  if (namesAnAgent) matchingTabs.add(AGENTS_TAB)
  return filterSettingsTabsBySearch(tabs, matchingTabs)
}
