import { renderHook, waitFor } from '@testing-library/react'
import type { TCodeBlockElement } from 'platejs'
import { Plate, createPlateEditor, usePlateStore } from 'platejs/react'
import type { ReactNode } from 'react'
import { describe, expect, it } from 'vitest'
import { useRedecorateWhenGrammarReady } from '@/components/editor/plugins/code-block/use-redecorate-when-grammar-ready'
import { CodeBlockKit } from '@/components/editor/plugins/code-block/code-block-kit'
import { grammarFor } from '@/features/editor/lib/grammar/shiki-grammars'

const GRAMMAR_TIMEOUT_MS = 20_000

function codeBlock(lang: string): TCodeBlockElement {
  return {
    type: 'code_block',
    lang,
    children: [{ type: 'code_line', children: [{ text: 'const x = 1' }] }],
  }
}

function mount(element: TCodeBlockElement) {
  const editor = createPlateEditor({ plugins: CodeBlockKit, value: [element] })
  const wrapper = ({ children }: { children: ReactNode }) => (
    <Plate editor={editor}>{children}</Plate>
  )
  return renderHook(
    () => {
      useRedecorateWhenGrammarReady(editor, editor.children[0] as TCodeBlockElement)
      return usePlateStore()
    },
    { wrapper },
  )
}

const versionOf = (store: { get(key: 'versionDecorate'): number | null | undefined }) =>
  store.get('versionDecorate') ?? 0

describe('useRedecorateWhenGrammarReady', () => {
  it(
    'redecorates the block once its language grammar finishes loading',
    async () => {
      const { result } = mount(codeBlock('javascript'))
      const before = versionOf(result.current)
      grammarFor('javascript')
      await waitFor(() => expect(versionOf(result.current)).toBeGreaterThan(before), {
        timeout: GRAMMAR_TIMEOUT_MS,
      })
    },
    GRAMMAR_TIMEOUT_MS + 5_000,
  )
})
