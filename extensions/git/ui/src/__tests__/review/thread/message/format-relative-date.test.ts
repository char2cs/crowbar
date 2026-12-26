import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { formatRelativeDate } from '@/review/thread/message/format-relative-date'

const NOW = new Date('2026-03-20T12:00:00Z')

describe('formatRelativeDate', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(NOW)
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it.each([
    { at: '2026-03-20T11:59:30Z', shown: 'just now' },
    { at: '2026-03-20T11:30:00Z', shown: '30m ago' },
    { at: '2026-03-20T07:00:00Z', shown: '5h ago' },
    { at: '2026-03-19T09:00:00Z', shown: 'yesterday' },
    { at: '2026-03-16T12:00:00Z', shown: '4d ago' },
    { at: '2026-01-02T12:00:00Z', shown: '1/2/2026' },
    { at: 'not a date', shown: 'not a date' },
  ])('shows $at as "$shown"', ({ at, shown }) => {
    expect(formatRelativeDate(at)).toBe(shown)
  })

  it('accepts a Date and reports an invalid one as unknown', () => {
    expect(formatRelativeDate(new Date('2026-03-20T11:00:00Z'))).toBe('1h ago')
    expect(formatRelativeDate(new Date(Number.NaN))).toBe('unknown')
  })
})
