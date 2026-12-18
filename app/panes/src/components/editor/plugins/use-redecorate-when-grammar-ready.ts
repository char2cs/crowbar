import { useEffect } from 'react'
import { CODE_LINE_TO_DECORATIONS, setCodeBlockToDecorations } from '@platejs/code-block'
import { type TCodeBlockElement, type TElement, NodeApi } from 'platejs'
import { type PlateEditor, usePlateStore } from 'platejs/react'
import { onGrammarReady, readyLanguageIds } from '@/features/editor/lib/grammar/shiki-grammars'

function decoratedPlain(element: TCodeBlockElement): boolean {
  const lines = element.children as TElement[]
  return (
    lines.some((line) => NodeApi.string(line) !== '') &&
    lines.every((line) => !CODE_LINE_TO_DECORATIONS.get(line)?.length)
  )
}

function redecorateBlock(
  editor: PlateEditor,
  element: TCodeBlockElement,
  plateStore: ReturnType<typeof usePlateStore>,
): void {
  const path = editor.api.findPath(element)
  if (!path) return
  setCodeBlockToDecorations(editor, [element, path])
  plateStore.set('versionDecorate', (plateStore.get('versionDecorate') ?? 0) + 1)
}

export function useRedecorateWhenGrammarReady(
  editor: PlateEditor,
  element: TCodeBlockElement,
): void {
  const plateStore = usePlateStore()
  useEffect(() => {
    const lang = element.lang
    if (!lang) return
    const redecorate = () => redecorateBlock(editor, element, plateStore)
    const off = onGrammarReady((ready) => (ready === lang ? redecorate() : undefined))
    if (readyLanguageIds().includes(lang) && decoratedPlain(element)) redecorate()
    return off
  }, [editor, element, plateStore])
}
