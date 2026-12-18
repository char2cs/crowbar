import { createRef } from 'react'
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ComposerField } from '@/features/agent/composer/field/composer-field'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'

const ref = createRef<ChatMarkdownEditorHandle>()

const onShapeChange = vi.fn()

function drawField(
  chatId: string,
  placement: 'document' | 'dock' = 'dock',
  onKeyDown: () => void = vi.fn(),
) {
  render(
    <ComposerField
      ref={ref}
      wsId="w1"
      chatId={chatId}
      placement={placement}
      placeholder=""
      expanded={false}
      onShapeChange={onShapeChange}
      onKeyDown={onKeyDown}
      onHeightChange={vi.fn()}
    />,
  )
}

function endPage() {
  const onDisk = Array.from({ length: localStorage.length }, (_, at) => {
    const key = localStorage.key(at)!
    return [key, localStorage.getItem(key)!] as const
  })
  cleanup()
  localStorage.clear()
  for (const [key, value] of onDisk) localStorage.setItem(key, value)
}

async function change(edit: () => void) {
  await act(async () => edit())
}

function reopen(chatId: string) {
  endPage()
  drawField(chatId)
  return ref.current?.getMarkdown()
}

describe('ComposerField — a chat keeps its unsent draft', () => {
  it('keeps the latest words when the page ends without being told, to that chat only', async () => {
    drawField('c1')
    await change(() => ref.current?.setMarkdown('older words'))
    expect(reopen('c1')).toBe('older words')

    await change(() => ref.current?.setMarkdown('qqq'))
    await change(() => ref.current?.appendMarkdown('newtext'))

    expect(reopen('c2')).toBe('')
    expect(reopen('c1')).toBe('qqq\n\nnewtext')
  })

  it('does not bring deleted words back', async () => {
    drawField('c6')
    await change(() => ref.current?.setMarkdown('delete me'))
    expect(reopen('c6')).toBe('delete me')

    await change(() => ref.current?.setMarkdown(''))

    expect(reopen('c6')).toBe('')
  })

  it('forgets the draft once a send clears the box', async () => {
    drawField('c3')
    await change(() => ref.current?.setMarkdown('about to send'))
    await change(() => ref.current?.clear())

    expect(reopen('c3')).toBe('')
  })

  it('keeps words written in the same turn the box goes away', async () => {
    drawField('c7')

    await change(() => {
      ref.current?.setMarkdown('handed back')
      cleanup()
    })
    drawField('c7')

    expect(ref.current?.getMarkdown()).toBe('handed back')
  })
})

describe('ComposerField — an @ path', () => {
  it('reports the @ path before the caret, and completes it in place', () => {
    drawField('c4')
    act(() => ref.current?.setMarkdown('see @src/ma'))
    expect(onShapeChange).toHaveBeenLastCalledWith(
      expect.objectContaining({ mentionQuery: 'src/ma' }),
      'load',
    )

    act(() => ref.current?.completeMention('@src/main.ts '))
    expect(ref.current?.getMarkdown().trim()).toBe('see @src/main.ts')
    expect(onShapeChange).toHaveBeenLastCalledWith(
      expect.objectContaining({ mentionQuery: null }),
      'edit',
    )
  })
})

describe('ComposerField — a command', () => {
  it('starts one in an empty box with a bare slash', () => {
    drawField('c5')
    act(() => ref.current?.startCommand())

    expect(ref.current?.getMarkdown().trim()).toBe('/')
    expect(onShapeChange).toHaveBeenLastCalledWith(
      expect.objectContaining({ slashQuery: '' }),
      'edit',
    )
  })

  it('starts one above a draft, which stays under it', () => {
    drawField('c6')
    act(() => ref.current?.setMarkdown('fix the rounding'))
    act(() => ref.current?.startCommand())

    expect(ref.current?.getMarkdown().trim()).toBe('/\n\nfix the rounding')
    expect(onShapeChange).toHaveBeenLastCalledWith(
      expect.objectContaining({ slashQuery: '' }),
      'edit',
    )
  })

  it('completes the command line and leaves the lines below it alone', () => {
    drawField('c7')
    act(() => ref.current?.setMarkdown('/he\n\nfix the rounding'))
    act(() => ref.current?.completeCommand('/help '))

    expect(ref.current?.getMarkdown().trim()).toBe('/help\n\nfix the rounding')
  })
})

describe('ComposerField — Enter', () => {
  afterEach(cleanup)

  const enter = (init: { metaKey?: boolean; ctrlKey?: boolean } = {}) => {
    const box = screen.getByRole('textbox')
    Object.defineProperty(box, 'isContentEditable', { value: true, configurable: true })
    act(() => box.focus())
    fireEvent.keyDown(box, { key: 'Enter', ...init })
  }

  it('goes to the chat in the pill, which sends on it', () => {
    const onKeyDown = vi.fn()
    drawField('e1', 'dock', onKeyDown)
    enter()
    expect(onKeyDown).toHaveBeenCalledTimes(1)
  })

  it('is a new line in the document: the chat never sees it', () => {
    const onKeyDown = vi.fn()
    drawField('e2', 'document', onKeyDown)
    enter()
    expect(onKeyDown).not.toHaveBeenCalled()
  })

  it.each([{ metaKey: true }, { ctrlKey: true }])(
    'sends from the document on %o + Enter',
    (mod) => {
      const onKeyDown = vi.fn()
      drawField('e3', 'document', onKeyDown)
      enter(mod)
      expect(onKeyDown).toHaveBeenCalledTimes(1)
    },
  )

  it('hands an open command to the picker even in the document', () => {
    const onKeyDown = vi.fn()
    drawField('e4', 'document', onKeyDown)
    act(() => ref.current?.startCommand())
    enter()
    expect(onKeyDown).toHaveBeenCalledTimes(1)
  })
})
