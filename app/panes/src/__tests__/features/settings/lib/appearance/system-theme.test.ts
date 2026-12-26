import { afterEach, describe, expect, it, vi } from 'vitest'
import { getSystemThemePreference } from '@/features/settings/lib/appearance/system-theme'

afterEach(() => vi.unstubAllGlobals())

const stubMatchMedia = (matchMedia: unknown) => vi.stubGlobal('matchMedia', matchMedia)

describe('getSystemThemePreference', () => {
  it.each([
    ['prefers dark', () => ({ matches: true }), 'dark'],
    ['prefers light', () => ({ matches: false }), 'light'],
    [
      'matchMedia throws',
      () => {
        throw new Error('unsupported')
      },
      'dark',
    ],
  ])('returns the system theme when the system %s', (_name, matchMedia, expected) => {
    vi.spyOn(console, 'warn').mockImplementation(() => {})
    stubMatchMedia(matchMedia)

    expect(getSystemThemePreference()).toBe(expected)
  })

  it('defaults to dark when matchMedia is unavailable', () => {
    stubMatchMedia(undefined)

    expect(getSystemThemePreference()).toBe('dark')
  })
})
