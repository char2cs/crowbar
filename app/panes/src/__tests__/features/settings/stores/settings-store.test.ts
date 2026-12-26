import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { STORAGE_PREFIX } from '@/features/settings/lib/storage/settings-persistence'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

const DEBOUNCE_MS = 300
const settings = () => useSettingsStore.getState().settings
const search = () => useSettingsStore.getState().search

beforeEach(() => {
  localStorage.clear()
  useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() })
  useSettingsStore.getState().clearSearch()
})

afterEach(() => vi.useRealTimers())

describe('settings store', () => {
  it('updates a setting normalized and persists it after the debounce', async () => {
    vi.useFakeTimers()

    await useSettingsStore.getState().updateSetting('browserZoom', 900)
    expect(settings().browserZoom).toBe(300)
    vi.advanceTimersByTime(DEBOUNCE_MS)

    expect(localStorage.getItem(`${STORAGE_PREFIX}browserZoom`)).toBe('300')
  })

  it('resets everything to defaults', async () => {
    await useSettingsStore.getState().updateSetting('fontSize', 21)

    await useSettingsStore.getState().resetToDefaults()

    expect(settings()).toEqual(getDefaultSettingsSnapshot())
  })

  it.each([
    ['valid settings JSON', JSON.stringify({ fontSize: 17 }), true, 17],
    [
      'an unknown-only object',
      JSON.stringify({ nothing: 1 }),
      false,
      getDefaultSettingsSnapshot().fontSize,
    ],
    ['malformed JSON', '{oops', false, getDefaultSettingsSnapshot().fontSize],
  ])('imports %s', (_name, json, accepted, fontSize) => {
    vi.spyOn(console, 'error').mockImplementation(() => {})

    expect(useSettingsStore.getState().updateSettingsFromJSON(json)).toBe(accepted)
    expect(settings().fontSize).toBe(fontSize)
  })

  it('finds a setting through search and clears it again', async () => {
    useSettingsStore.getState().setSearchQuery('font')
    await vi.waitFor(() => expect(search().results.length).toBeGreaterThan(0))
    expect(search().isSearching).toBe(false)

    useSettingsStore.getState().clearSearch()

    expect(search()).toEqual({ query: '', results: [], isSearching: false })
  })

  it('returns no results for a blank query', () => {
    useSettingsStore.getState().setSearchQuery('   ')

    expect(search().results).toEqual([])
  })
})
