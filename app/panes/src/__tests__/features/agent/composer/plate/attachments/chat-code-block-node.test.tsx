import { describe, expect, it } from 'vitest'
import type { TCodeBlockElement } from 'platejs'
import { excalidrawSceneFromCodeBlock } from '@/features/agent/composer/plate/attachments/chat-code-block-node'

function codeBlockElement(lang: string, lines: string[]): TCodeBlockElement {
  return {
    type: 'code_block',
    lang,
    children: lines.map((text) => ({ type: 'code_line', children: [{ text }] })),
  } as unknown as TCodeBlockElement
}

describe('excalidrawSceneFromCodeBlock', () => {
  it('returns the SAME scene reference for two different node objects with identical source text', () => {
    const scene = JSON.stringify({ elements: [{ type: 'rectangle' }], appState: {} })
    const a = codeBlockElement('excalidraw:AbC123xy', [scene])
    const b = codeBlockElement('excalidraw:AbC123xy', [scene])
    expect(a).not.toBe(b)
    expect(excalidrawSceneFromCodeBlock(a)).toBe(excalidrawSceneFromCodeBlock(b))
  })

  it.each([
    { name: 'a text-attachment tag', lang: 'text-attachment:AbC123xy' },
    { name: 'an unrelated language', lang: 'go' },
  ])('finds no scene in $name', ({ lang }) => {
    expect(excalidrawSceneFromCodeBlock(codeBlockElement(lang, ['{}']))).toBeNull()
  })
})
