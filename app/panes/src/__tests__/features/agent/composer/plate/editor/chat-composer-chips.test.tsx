import { createRef } from 'react'
import { act, cleanup, render } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ChatMarkdownEditor } from '@/features/agent/composer/plate/editor/chat-markdown-editor'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'

afterEach(cleanup)

async function draw(markdown: string) {
  const ref = createRef<ChatMarkdownEditorHandle>()
  const view = render(
    <ChatMarkdownEditor
      ref={ref}
      placeholder=""
      ariaLabel="Message the agent"
      onShapeChange={vi.fn()}
      onKeyDown={vi.fn()}
    />,
  )
  await act(async () => ref.current?.setMarkdown(markdown))
  return view.container
}

const chips = (root: HTMLElement, kind: 'slash' | 'ref') =>
  [...root.querySelectorAll(`[data-chip="${kind}"]`)].map((el) => el.textContent)

describe('the draft marks a slash command and a file reference as chips', () => {
  it('marks a command and an @path inside the text, leaving the text itself unchanged', async () => {
    const md = 'Start in @web/src/cart/store.ts then run /review on the diff.'
    const root = await draw(md)
    expect(chips(root, 'slash')).toEqual(['/review'])
    expect(chips(root, 'ref')).toEqual(['@web/src/cart/store.ts'])
    expect(root.textContent).toContain(md)
  })

  it('does not mark a slash inside a path or a URL', async () => {
    const root = await draw('see src/a/b.ts and https://x.dev/y/z')
    expect(chips(root, 'slash')).toEqual([])
  })

  it('marks nothing in a code block', async () => {
    const root = await draw('```\n/review @a/b.ts\n```')
    expect(chips(root, 'slash')).toEqual([])
    expect(chips(root, 'ref')).toEqual([])
  })
})

const ligatures = (root: HTMLElement) =>
  [...root.querySelectorAll('[data-typographic-ligature]')].map((el) => el.textContent)

describe('the draft shows typographic ligatures without changing what is sent', () => {
  it.each([
    ['a -> b <=> c', ['->', '<=>']],
    ['wait... then go --> there', ['...', '-->']],
  ])('marks the sequences in %s and sends the text as typed', async (md, expected) => {
    const ref = createRef<ChatMarkdownEditorHandle>()
    const { container } = render(
      <ChatMarkdownEditor
        ref={ref}
        placeholder=""
        ariaLabel="Message the agent"
        onShapeChange={vi.fn()}
        onKeyDown={vi.fn()}
      />,
    )
    await act(async () => ref.current?.setMarkdown(md))
    expect(ligatures(container)).toEqual(expected)
    expect(container.textContent).toContain(md)
    expect(ref.current?.getMarkdown().trim()).toBe(md)
  })

  it.each([
    ['a file reference', 'see @notes/plan... -> next', ['->']],
    ['a slash command', 'run /fix-> and then != stop', ['!=']],
  ])('marks nothing inside %s', async (_label, md, expected) => {
    expect(ligatures(await draw(md))).toEqual(expected)
  })
})
