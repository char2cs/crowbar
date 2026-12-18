import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { StateStack } from 'shiki/textmate'
import type { ShikiGrammar } from '@/features/editor/lib/grammar/shiki-grammar'

const grammars = vi.hoisted(() => new Map<string, ShikiGrammar>())

vi.mock('@/features/editor/lib/grammar/shiki-grammars', () => ({
  grammarFor: (languageId: string) => grammars.get(languageId) ?? null,
}))

import type { shikiTokensInRange as shikiTokensInRangeFn } from '@/features/editor/monaco/theme/shiki-token'

type TokenizerModel = Parameters<typeof shikiTokensInRangeFn>[0]
type FakeToken = { startIndex: number; endIndex: number; scopes: string[] }

let shikiTokensInRange: typeof shikiTokensInRangeFn

interface FakeStack {
  inComment: boolean
}

function scopeForWord(word: string): string {
  if (word.startsWith('fn')) return 'entity.name.function.fake'
  if (word.startsWith('T')) return 'entity.name.type.fake'
  if (word.startsWith('K')) return 'keyword.control.fake'
  return 'variable.other.fake'
}

function scopesFor(word: string, stack: FakeStack): string[] {
  if (stack.inComment) return ['source.fake', 'comment.block.fake', 'entity.name.type.fake']
  return ['source.fake', scopeForWord(word)]
}

function wordTokens(line: string, start: FakeStack): { tokens: FakeToken[]; end: FakeStack } {
  const stack = { ...start }
  let cursor = 0
  const tokens = [...line.matchAll(/\S+/g)].map((match) => {
    const word = match[0]
    const end = match.index + word.length
    if (word === '/*') stack.inComment = true
    const token = { startIndex: cursor, endIndex: end, scopes: scopesFor(word, stack) }
    cursor = end
    if (word === '*/') stack.inComment = false
    return token
  })
  if (cursor < line.length) {
    tokens.push({ startIndex: cursor, endIndex: line.length, scopes: ['source.fake'] })
  }
  return { tokens, end: stack }
}

function tokenizeFakeLine(line: string, prevState: StateStack | null) {
  const start = (prevState as unknown as FakeStack | null) ?? { inComment: false }
  const { tokens, end } = wordTokens(line, start)
  return { tokens, ruleStack: end as unknown as StateStack }
}

function fakeGrammar(): ShikiGrammar {
  return { tokenizeLine: tokenizeFakeLine }
}

type ChangeListener = (e: { changes: { range: { startLineNumber: number } }[] }) => void

function fakeModel(uri: string, lines: string[]) {
  let changeListener: ChangeListener | null = null
  const noopSubscription = { dispose: () => {} }
  function onChange(listener: ChangeListener) {
    changeListener = listener
    return noopSubscription
  }
  const model: TokenizerModel = {
    uri: { toString: () => uri },
    getLineCount: () => lines.length,
    getLineContent: (lineNumber: number) => lines[lineNumber - 1] ?? '',
    onDidChangeContent: onChange,
    onWillDispose: () => noopSubscription,
  }
  const edit = (lineNumber: number) =>
    changeListener?.({ changes: [{ range: { startLineNumber: lineNumber } }] })
  return { model, edit }
}

beforeEach(async () => {
  vi.resetModules()
  ;({ shikiTokensInRange } = await import('@/features/editor/monaco/theme/shiki-token'))
  grammars.clear()
})

afterEach(() => {
  vi.useRealTimers()
})

function register(languageId: string): void {
  grammars.set(languageId, fakeGrammar())
}

async function warm(model: TokenizerModel, languageId: string, endRow = 0): Promise<void> {
  const onReady = vi.fn()
  shikiTokensInRange(model, languageId, { start: 0, end: endRow }, onReady)
  await vi.waitFor(() => expect(onReady).toHaveBeenCalled())
}

describe('shikiTokensInRange', () => {
  it('stays null until the grammar is ready, then defers its first compile', async () => {
    const onReady = vi.fn()
    const { model } = fakeModel('file:///a.fake', ['Tfoo fnBar'])

    expect(shikiTokensInRange(model, 'fakelang', { start: 0, end: 0 }, onReady)).toBeNull()

    register('fakelang')
    expect(shikiTokensInRange(model, 'fakelang', { start: 0, end: 0 }, onReady)).toBeNull()
    expect(onReady).not.toHaveBeenCalled()
    await vi.waitFor(() => expect(onReady).toHaveBeenCalledOnce())

    const tokens = shikiTokensInRange(model, 'fakelang', { start: 0, end: 0 }, onReady)
    expect(tokens?.map((t) => t.category)).toEqual(['type', 'function'])
  })

  it.each([
    [
      '  fnRun  Tfoo  Kif  x',
      [
        { category: 'function', row: 0, start: 2, end: 7 },
        { category: 'type', row: 0, start: 9, end: 13 },
        { category: 'variable', row: 0, start: 20, end: 21 },
      ],
    ],
    ['Tfoo   ', [{ category: 'type', row: 0, start: 0, end: 4 }]],
  ])(
    'emits categories for %j, trimming the whitespace grammars pad tokens with',
    async (line, expected) => {
      register('fakelang')
      const { model } = fakeModel('file:///pad.fake', [line])
      await warm(model, 'fakelang')

      expect(shikiTokensInRange(model, 'fakelang', { start: 0, end: 0 }, () => {})).toEqual(
        expected,
      )
    },
  )

  it('resumes from the rule stack above the viewport instead of re-reading the file', async () => {
    register('fakelang')
    const lines = ['/*', 'Tinside', '*/', 'Tafter']
    const { model } = fakeModel('file:///block.fake', lines)
    await warm(model, 'fakelang')

    expect(shikiTokensInRange(model, 'fakelang', { start: 1, end: 1 }, () => {})).toEqual([])
    expect(
      shikiTokensInRange(model, 'fakelang', { start: 3, end: 3 }, () => {})?.[0]?.category,
    ).toBe('type')
  })

  it('drops only the rule stacks below an edit, keeping the ones above it', async () => {
    register('fakelang')
    const lines = ['Ta', 'Tb', '/*', 'Tc', '*/', 'Td']
    const { model, edit } = fakeModel('file:///edit.fake', lines)
    await warm(model, 'fakelang', 5)
    shikiTokensInRange(model, 'fakelang', { start: 0, end: 5 }, () => {})

    lines[2] = 'Tnow'
    edit(3)

    const tokens = shikiTokensInRange(model, 'fakelang', { start: 2, end: 3 }, () => {})
    expect(tokens?.map((t) => t.category)).toEqual(['type', 'type'])
  })

  it('defers a jump past the synchronous budget to a background walk', async () => {
    register('fakelang')
    const lines = Array.from({ length: 2600 }, () => 'Tx')
    const { model } = fakeModel('file:///big.fake', lines)

    await warm(model, 'fakelang')

    vi.useFakeTimers()
    const onReady = vi.fn()
    expect(shikiTokensInRange(model, 'fakelang', { start: 2400, end: 2450 }, onReady)).toBeNull()
    expect(onReady).not.toHaveBeenCalled()

    await vi.advanceTimersByTimeAsync(10)
    expect(onReady).toHaveBeenCalled()
    expect(shikiTokensInRange(model, 'fakelang', { start: 2400, end: 2450 }, onReady)).toHaveLength(
      51,
    )
  })
})
