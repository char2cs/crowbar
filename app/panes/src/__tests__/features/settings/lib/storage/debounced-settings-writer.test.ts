import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DebouncedSettingsWriter } from '@/features/settings/lib/storage/debounced-settings-writer'

const DEBOUNCE_MS = 300
const ALMOST = DEBOUNCE_MS - 1

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

describe('DebouncedSettingsWriter', () => {
  it.each([
    ['before the window elapses', ALMOST, 0],
    ['once the window elapses', DEBOUNCE_MS, 1],
  ])('flushes %s: %s ms -> %s calls', (_name, elapsed, calls) => {
    const flush = vi.fn()
    new DebouncedSettingsWriter(flush).schedule({ fontSize: 15 })

    vi.advanceTimersByTime(elapsed)

    expect(flush).toHaveBeenCalledTimes(calls)
  })

  it('merges schedules inside the window into one flush', () => {
    const flush = vi.fn()
    const writer = new DebouncedSettingsWriter(flush)
    writer.schedule({ fontSize: 15 })
    vi.advanceTimersByTime(ALMOST)
    writer.schedule({ wordWrap: true })

    vi.advanceTimersByTime(DEBOUNCE_MS)

    expect(flush).toHaveBeenCalledTimes(1)
    expect(flush).toHaveBeenCalledWith({ fontSize: 15, wordWrap: true })
  })

  it('starts fresh after a flush', () => {
    const flush = vi.fn()
    const writer = new DebouncedSettingsWriter(flush)
    writer.schedule({ fontSize: 15 })
    vi.advanceTimersByTime(DEBOUNCE_MS)

    writer.schedule({ wordWrap: true })
    vi.advanceTimersByTime(DEBOUNCE_MS)

    expect(flush).toHaveBeenLastCalledWith({ wordWrap: true })
  })
})
