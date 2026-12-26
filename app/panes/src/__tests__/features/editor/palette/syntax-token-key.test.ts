import { describe, expect, it } from 'vitest'
import { SYNTAX_TOKEN_KEYS } from '@/features/editor/palette/syntax-token-key'

describe('SYNTAX_TOKEN_KEYS', () => {
  it('lists each token key once', () => {
    expect(new Set(SYNTAX_TOKEN_KEYS).size).toBe(SYNTAX_TOKEN_KEYS.length)
  })

  it.each(['keyword', 'string', 'comment', 'markdown-heading'])('includes %s', (key) => {
    expect(SYNTAX_TOKEN_KEYS).toContain(key)
  })
})
