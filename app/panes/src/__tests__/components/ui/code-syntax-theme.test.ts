import { describe, expect, it } from 'vitest'
import { CODE_SYNTAX_THEME } from '@/components/ui/code-syntax-theme'

describe('CODE_SYNTAX_THEME', () => {
  it.each(['hljs-keyword', 'hljs-string', 'hljs-comment', 'hljs-title'])(
    'colours the %s token in both light and dark',
    (token) => {
      expect(CODE_SYNTAX_THEME).toContain(`.${token}`)
      expect(CODE_SYNTAX_THEME).toContain('dark:**:[')
    },
  )
})
