import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import {
  loadPersistedSettings,
  mergeStoredSetting,
  persistSettings,
  persistSettingsDebounced,
  persistStoredSettings,
  STORAGE_PREFIX,
} from '@/features/settings/lib/storage/settings-persistence'

const DEBOUNCE_MS = 300
const stored = (key: string) => localStorage.getItem(STORAGE_PREFIX + key)

beforeEach(() => localStorage.clear())
afterEach(() => vi.useRealTimers())

describe('settings persistence', () => {
  it('loads defaults when nothing is stored', () => {
    expect(loadPersistedSettings()).toEqual(getDefaultSettingsSnapshot())
  })

  it('round-trips a persisted setting', () => {
    persistSettings({ fontSize: 19 })

    expect(loadPersistedSettings().fontSize).toBe(19)
  })

  it('ignores a stored value that is not valid JSON', () => {
    localStorage.setItem(`${STORAGE_PREFIX}fontSize`, '{oops')

    expect(loadPersistedSettings().fontSize).toBe(getDefaultSettingsSnapshot().fontSize)
  })

  it('rewrites only the settings that were already stored', () => {
    persistSettings({ fontSize: 19 })

    persistStoredSettings({ ...getDefaultSettingsSnapshot(), fontSize: 20, wordWrap: true })

    expect(stored('fontSize')).toBe('20')
    expect(stored('wordWrap')).toBeNull()
  })

  it.each([
    ['merges a stored object over its default', { a: 1, b: 2 }, { b: 3 }, { a: 1, b: 3 }],
    ['replaces a primitive default', 5, 7, 7],
    ['replaces an array default', [1], [2], [2]],
  ])('mergeStoredSetting %s', (_name, fallback, storedValue, expected) => {
    expect(mergeStoredSetting(fallback, storedValue)).toEqual(expected)
  })

  it('writes debounced settings once the window elapses', () => {
    vi.useFakeTimers()

    persistSettingsDebounced({ fontSize: 21 })
    expect(stored('fontSize')).toBeNull()
    vi.advanceTimersByTime(DEBOUNCE_MS)

    expect(stored('fontSize')).toBe('21')
  })
})
