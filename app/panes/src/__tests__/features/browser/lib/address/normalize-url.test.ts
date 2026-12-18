import { describe, expect, it } from 'vitest'
import { normalizeBrowserUrl } from '@/features/browser/lib/address/normalize-url'
import { searchTemplateFor } from '@/features/browser/lib/address/search-engines'

const DDG = searchTemplateFor('duckduckgo', '')

describe('normalizeBrowserUrl', () => {
  it.each([
    ['prefixes a bare host with https', 'example.com', 'https://example.com'],
    [
      'prefixes a bare host with a path and query',
      'docs.rs/tauri?x=1',
      'https://docs.rs/tauri?x=1',
    ],
    ['keeps an explicit http url as typed', 'http://example.com/a?b=1', 'http://example.com/a?b=1'],
    ['keeps an explicit https url as typed', 'HTTPS://example.com', 'HTTPS://example.com'],
    ['trims surrounding whitespace', '  example.com  ', 'https://example.com'],
    ['treats localhost as http', 'localhost:3000', 'http://localhost:3000'],
    ['treats a loopback address as http', '127.0.0.1:8080/x', 'http://127.0.0.1:8080/x'],
    [
      'searches for text that is not a host, encoding the query',
      'best pizza & pasta',
      'https://duckduckgo.com/?q=best%20pizza%20%26%20pasta',
    ],
    ['searches for a single word', 'cats', 'https://duckduckgo.com/?q=cats'],
    [
      'never hands a non-web scheme to the webview, it searches for it',
      'javascript:alert(1)',
      'https://duckduckgo.com/?q=javascript%3Aalert(1)',
    ],
  ])('%s', (_case, input, expected) => {
    expect(normalizeBrowserUrl(input, DDG)).toBe(expected)
  })

  it('returns null for empty input', () => {
    expect(normalizeBrowserUrl('   ', DDG)).toBeNull()
  })
})
