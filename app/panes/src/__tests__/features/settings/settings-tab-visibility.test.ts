import { describe, expect, it } from 'vitest'
import { filterSettingsTabsBySearch } from '@/features/settings/lib/settings-tab-visibility'
import type { SettingsTab } from '@/features/window/stores/ui-state-store'

const tabs = [{ id: 'appearance' }, { id: 'editor' }, { id: 'terminal' }] satisfies Array<{
  id: SettingsTab
}>

function visibleIds(matchingTabs: Set<SettingsTab> | null) {
  return filterSettingsTabsBySearch(tabs, matchingTabs).map((tab) => tab.id)
}

describe('filterSettingsTabsBySearch', () => {
  it('keeps every tab when no search is active', () => {
    expect(visibleIds(null)).toEqual(['appearance', 'editor', 'terminal'])
  })

  it('keeps only the tabs the search matched', () => {
    expect(visibleIds(new Set<SettingsTab>(['terminal']))).toEqual(['terminal'])
  })

  it('preserves the declared tab order rather than the match order', () => {
    expect(visibleIds(new Set<SettingsTab>(['terminal', 'appearance']))).toEqual([
      'appearance',
      'terminal',
    ])
  })

  it('returns nothing when the search matched no tab', () => {
    expect(visibleIds(new Set<SettingsTab>())).toEqual([])
  })
})
