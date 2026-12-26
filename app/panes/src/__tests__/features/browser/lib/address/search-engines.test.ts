import { describe, expect, it } from 'vitest'
import {
  isUsableSearchTemplate,
  searchTemplateFor,
} from '@/features/browser/lib/address/search-engines'

const DDG = searchTemplateFor('duckduckgo', '')

describe('searchTemplateFor', () => {
  it.each([
    ['google', 'google.com/search?q=%s'],
    ['bing', 'bing.com/search?q=%s'],
    ['brave', 'search.brave.com/search?q=%s'],
    ['duckduckgo', 'duckduckgo.com/?q=%s'],
  ] as const)('maps %s to its own search url', (engine, expected) => {
    expect(searchTemplateFor(engine, '')).toContain(expected)
  })

  it('uses a custom template that is an http(s) url with %s', () => {
    expect(searchTemplateFor('custom', 'https://kagi.com/search?q=%s')).toBe(
      'https://kagi.com/search?q=%s',
    )
  })

  it.each(['https://kagi.com/search', 'javascript:%s', ''])(
    'falls back to the default engine for the unusable custom template %j',
    (template) => {
      expect(searchTemplateFor('custom', template)).toBe(DDG)
    },
  )
})

describe('isUsableSearchTemplate', () => {
  it.each([
    ['https://kagi.com/search?q=%s', true],
    ['http://example.com/?q=%s', true],
    ['https://kagi.com/search', false],
    ['ftp://example.com/%s', false],
    ['https://exa mple.com/%s', false],
  ])('%s is %s', (template, usable) => {
    expect(isUsableSearchTemplate(template)).toBe(usable)
  })
})
