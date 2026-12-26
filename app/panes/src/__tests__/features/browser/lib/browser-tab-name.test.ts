import { describe, expect, it } from 'vitest'
import { browserTabName } from '@/features/browser/lib/browser-tab-name'

describe('browserTabName', () => {
  it.each([
    ['prefers the page title', 'Example', 'https://example.com/x', 'Example'],
    ['falls back to the host', undefined, 'https://example.com/x', 'example.com'],
    ['treats a blank title as no title', '   ', 'https://example.com/x', 'example.com'],
    ['is "Browser" for an empty tab', undefined, '', 'Browser'],
    ['is the raw url when it does not parse', '', 'not a url', 'not a url'],
  ])('%s', (_case, title, url, expected) => {
    expect(browserTabName(title, url)).toBe(expected)
  })
})
