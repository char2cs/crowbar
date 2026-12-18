import { describe, expect, it, vi } from 'vitest'

const fakeGrammars = vi.hoisted(() => new Map<string, unknown>())

vi.mock('@/features/editor/lib/grammar/shiki-grammars', async (importOriginal) => {
  const actual =
    await importOriginal<typeof import('@/features/editor/lib/grammar/shiki-grammars')>()
  return {
    ...actual,
    grammarFor: (lang: string) => fakeGrammars.get(lang) ?? actual.grammarFor(lang),
  }
})

import { createShikiLowlight } from '@/components/editor/plugins/code-block/shiki-lowlight'
import { grammarFor, onGrammarReady } from '@/features/editor/lib/grammar/shiki-grammars'

const span = (className: string, value: string) => ({
  type: 'element',
  tagName: 'span',
  properties: { className: [className] },
  children: [{ type: 'text', value }],
})

const keywordThenComment = {
  tokenizeLine: (line: string) => ({
    tokens: line.startsWith('let') ? letTokens(line) : [commentToken(line)],
    ruleStack: null as never,
  }),
}

function letTokens(line: string) {
  return [
    { startIndex: 0, endIndex: 3, scopes: ['source', 'storage.type'] },
    { startIndex: 3, endIndex: line.length, scopes: ['source'] },
  ]
}

function commentToken(line: string) {
  return { startIndex: 0, endIndex: line.length, scopes: ['source', 'comment.line'] }
}

let fakeCount = 0

function highlightWith(grammar: unknown, code: string, lowlight = createShikiLowlight()) {
  fakeCount += 1
  const lang = `fake-${fakeCount}`
  fakeGrammars.set(lang, grammar)
  return lowlight.highlight(lang, code)
}

function classesForScopes(scopes: string[]): string[] {
  const tokens = [{ startIndex: 0, endIndex: 1, scopes }]
  const grammar = { tokenizeLine: () => ({ tokens, ruleStack: null as never }) }
  const [node] = highlightWith(grammar, 'x').children
  return node.type === 'element' ? node.properties.className : []
}

describe('scope classes', () => {
  it.each([
    [['source.go', 'keyword.control.go'], ['hljs-keyword']],
    [['source.ts', 'string.quoted.double.ts'], ['hljs-string']],
    [
      ['source.ts', 'meta.function', 'entity.name.function.ts'],
      ['hljs-title', 'function_'],
    ],
    [['source.ts', 'comment.line.double-slash.ts'], ['hljs-comment']],
    [['source.ts', 'variable.other.readwrite.ts'], []],
  ])('maps %j onto %j, the classes the code block colors', (scopes, classes) => {
    expect(classesForScopes(scopes)).toEqual(classes)
  })
})

describe('block tokenizing', () => {
  it('emits spans for classified tokens, plain text otherwise, and a newline between lines', () => {
    expect(highlightWith(keywordThenComment, 'let x\n// hi')).toEqual({
      type: 'root',
      children: [
        span('hljs-keyword', 'let'),
        { type: 'text', value: ' x' },
        { type: 'text', value: '\n' },
        span('hljs-comment', '// hi'),
      ],
    })
  })

  it('resumes a block that grew from its first changed line, with that line’s state', () => {
    const tokenizeLine = vi.fn((line: string, prev: unknown) => ({
      tokens: [commentToken(line)],
      ruleStack: `after ${line} from ${String(prev)}` as never,
    }))
    const lowlight = createShikiLowlight()
    const fresh = highlightWith({ tokenizeLine }, 'a\nb\ncd\ne', lowlight)
    highlightWith({ tokenizeLine }, 'x')
    tokenizeLine.mockClear()

    const grammar = { tokenizeLine }
    highlightWith(grammar, 'a\nb\nc', lowlight)
    tokenizeLine.mockClear()
    const grown = highlightWith(grammar, 'a\nb\ncd\ne', lowlight)

    expect(tokenizeLine.mock.calls.map(([line]) => line)).toEqual(['cd', 'e'])
    expect(tokenizeLine.mock.calls[0]?.[1]).toBe('after b from after a from null')
    expect(grown).toEqual(fresh)

    tokenizeLine.mockClear()
    highlightWith(grammar, 'z\nb\ncd\ne', lowlight)
    expect(tokenizeLine.mock.calls.map(([line]) => line)).toEqual(['z', 'b', 'cd', 'e'])
  })
})

function listenOnce(resolve: (lang: string) => void): void {
  const off = onGrammarReady((lang) => {
    off()
    resolve(lang)
  })
}

const nextGrammarReady = () => new Promise<string>(listenOnce)

describe('shikiLowlight', () => {
  const shikiLowlight = createShikiLowlight()
  it('is plain until the grammar loads, announces it, then highlights with the real grammar', async () => {
    const ready = nextGrammarReady()

    expect(shikiLowlight.highlight('javascript', 'const x = 1')).toEqual({
      type: 'root',
      children: [],
    })
    expect(await ready).toBe('javascript')

    const hast = shikiLowlight.highlight('javascript', 'const x = "s" // c')
    const classes = hast.children.flatMap((c) =>
      c.type === 'element' ? c.properties.className : [],
    )
    expect(classes).toEqual(expect.arrayContaining(['hljs-keyword', 'hljs-string', 'hljs-comment']))
    expect(shikiLowlight.listLanguages()).toContain('javascript')
  }, 30_000)

  it('highlights at once a language the editor already loaded', async () => {
    grammarFor('python')
    await vi.waitFor(() => expect(grammarFor('python')).not.toBeNull(), { timeout: 10_000 })

    expect(shikiLowlight.highlight('python', 'def probe(): pass').children).not.toEqual([])
  }, 30_000)

  it('stays plain for a language shiki has no grammar for', () => {
    expect(shikiLowlight.highlight('not-a-language', 'x').children).toEqual([])
    expect(shikiLowlight.highlightAuto('x').children).toEqual([])
  })
})
