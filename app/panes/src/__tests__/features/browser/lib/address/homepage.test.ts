import { describe, expect, it } from 'vitest'
import { browserHomepage } from '@/features/browser/lib/address/homepage'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'

describe('browserHomepage', () => {
  it.each([
    {
      name: 'is undefined by default so a new tab keeps the blank address bar',
      homepage: undefined,
      expected: undefined,
    },
    {
      name: 'normalizes the configured page like the address bar would',
      homepage: 'example.com',
      expected: 'https://example.com',
    },
  ])('$name', ({ homepage, expected }) => {
    const base = getDefaultSettingsSnapshot()
    const settings = homepage === undefined ? base : { ...base, browserHomepage: homepage }
    expect(browserHomepage(settings)).toBe(expected)
  })
})
