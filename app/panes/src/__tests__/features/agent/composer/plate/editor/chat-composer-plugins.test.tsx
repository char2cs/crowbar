import { render } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { createStaticEditor, PlateStatic } from 'platejs/static'
import { MarkdownPlugin } from '@platejs/markdown'

import {
  chatComposerPlugins,
  chatComposerPluginsStatic,
} from '@/features/agent/composer/plate/editor/chat-composer-plugins'

const DROPPED_KEYS = new Set(['mark-floating-toolbar'])

describe('chatComposerPluginsStatic', () => {
  it('has the same plugin keys as chatComposerPlugins, minus the floating toolbar, in order', () => {
    expect(chatComposerPluginsStatic.map((p) => p.key)).toEqual(
      chatComposerPlugins.map((p) => p.key).filter((key) => !DROPPED_KEYS.has(key)),
    )
  })

  it('swaps only link, callout, inline code, code_block, code_syntax, list, paragraph and img; drops the floating toolbar and dnd rather than swapping them', () => {
    expect(chatComposerPluginsStatic.some((p) => DROPPED_KEYS.has(p.key))).toBe(false)
    const shared = chatComposerPluginsStatic.filter((p) => !DROPPED_KEYS.has(p.key))
    const interactiveWithoutDropped = chatComposerPlugins.filter((p) => !DROPPED_KEYS.has(p.key))
    const changed = shared.filter((plugin, i) => plugin !== interactiveWithoutDropped[i])
    expect(changed.map((p) => p.key).sort()).toEqual(
      ['a', 'callout', 'code', 'code_block', 'code_syntax', 'img', 'list', 'p', 'p'].sort(),
    )
  })
})

const line = (text: string) => ({ type: 'p', children: [{ text }] })

afterEach(() => vi.restoreAllMocks())

describe('chatComposerPlugins', () => {
  it('appends a block without serialising the document', () => {
    const editor = createPlateEditor({ plugins: chatComposerPlugins, value: [line('a')] })
    const stringify = vi.spyOn(JSON, 'stringify')
    editor.tf.insertNodes(line('b'), { at: [1] })
    expect(editor.children).toHaveLength(2)
    expect(stringify).not.toHaveBeenCalled()
  })

  it.each([
    ['highlight', '<mark>x</mark>'],
    ['subscript', '<sub>x</sub>'],
    ['superscript', '<sup>x</sup>'],
    ['underline', '<u>x</u>'],
    ['kbd', '<kbd>x</kbd>'],
  ])('writes %s text out as markdown', (mark, written) => {
    const value = [{ type: 'p', children: [{ text: 'x', [mark]: true }] }]
    const editor = createPlateEditor({ plugins: chatComposerPlugins, value })

    expect(editor.getApi(MarkdownPlugin).markdown.serialize().trim()).toBe(written)
  })

  it('still finds a node that is there and nothing where there is none', () => {
    const editor = createPlateEditor({ plugins: chatComposerPlugins, value: [line('a')] })
    expect(editor.api.node([0])?.[0]).toMatchObject(line('a'))
    expect(editor.api.node([3])).toBeUndefined()
    expect(editor.api.node([0, 4])).toBeUndefined()
  })

  it.each([
    [
      'live',
      (value: ReturnType<typeof line>[]) => {
        const editor = createPlateEditor({ plugins: chatComposerPlugins, value })
        return (
          <Plate editor={editor}>
            <PlateContent />
          </Plate>
        )
      },
    ],
    [
      'settled',
      (value: ReturnType<typeof line>[]) => (
        <PlateStatic editor={createStaticEditor({ plugins: chatComposerPluginsStatic, value })} />
      ),
    ],
  ])('shows a %s message with typographic ligatures over the same text', (_mode, view) => {
    const { container } = render(view([line('go -> there... now')]))
    const marked = [...container.querySelectorAll('[data-typographic-ligature]')]
    expect(marked.map((el) => el.textContent)).toEqual(['->', '...'])
    expect(container.textContent).toContain('go -> there... now')
  })
})
