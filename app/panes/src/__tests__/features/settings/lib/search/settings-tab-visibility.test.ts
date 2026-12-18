import { describe, expect, it } from 'vitest'
import { filterSettingsTabsBySearch } from '@/features/settings/lib/search/settings-tab-visibility'
import type { SettingsTab } from '@/features/window/stores/ui/settings-tab'

const tabs = [{ id: 'appearance' }, { id: 'editor' }, { id: 'terminal' }] satisfies Array<{
  id: SettingsTab
}>

describe('filterSettingsTabsBySearch', () => {
  it.each<[string, Set<SettingsTab> | null, SettingsTab[]]>([
    ['keeps every tab when no search is active', null, ['appearance', 'editor', 'terminal']],
    ['keeps only the matched tabs', new Set<SettingsTab>(['terminal']), ['terminal']],
    [
      'preserves declared order rather than match order',
      new Set<SettingsTab>(['terminal', 'appearance']),
      ['appearance', 'terminal'],
    ],
    ['returns nothing when no tab matched', new Set<SettingsTab>(), []],
  ])('%s', (_name, matching, expected) => {
    expect(filterSettingsTabsBySearch(tabs, matching).map((tab) => tab.id)).toEqual(expected)
  })
})
