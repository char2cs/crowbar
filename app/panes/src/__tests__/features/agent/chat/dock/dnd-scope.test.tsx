import { createRef, memo, Profiler, StrictMode } from 'react'
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/chat/dnd-scope.test.tsx
import { DndScope } from '@/features/agent/chat/dock/dnd-scope'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'
import { ChatMarkdownEditor } from '@/features/agent/composer/plate/editor/chat-markdown-editor'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
=======
import { DndScope } from '@/features/agent/chat/dock/dnd-scope'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'
import { ChatMarkdownEditor } from '@/features/agent/composer/plate/editor/chat-markdown-editor'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/chat/dock/dnd-scope.test.tsx

const dndRenders = vi.hoisted(() => ({ count: 0 }))
vi.mock('@dnd-kit/core', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@dnd-kit/core')>()
  const Counted = memo(function Counted(props: React.ComponentProps<typeof actual.DndContext>) {
    dndRenders.count++
    return <actual.DndContext {...props} />
  })
  return { ...actual, DndContext: Counted }
})

const FENCE = '```text-attachment:AbC123xy\nsome long pasted text\n```'

function stubLayout(rects: [Element, number, number][]) {
  const original = Element.prototype.getBoundingClientRect
  vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (this: Element) {
    const hit = rects.find(([el]) => el === this || el.contains(this))
    if (!hit) return original.call(this)
    const [, top, height] = hit
    return DOMRect.fromRect({ x: 0, y: top, width: 400, height })
  })
}

async function renderDocument() {
  const ref = createRef<ChatMarkdownEditorHandle>()
  render(
    <TooltipProvider>
      <DndScope>
        <ChatMarkdownEditor
          ref={ref}
          placeholder=""
          ariaLabel="Message the agent"
          onShapeChange={vi.fn()}
          onKeyDown={vi.fn()}
        />
      </DndScope>
    </TooltipProvider>,
  )
  await act(async () => {
    ref.current?.setMarkdown('first paragraph')
    ref.current?.insertAttachmentMarkdown(FENCE)
    ref.current?.insertAttachmentMarkdown('second paragraph')
  })
  const handle = await screen.findByRole('button', { name: /reorder this attachment/i })
  const first = screen.getByText('first paragraph').closest('.slate-p')!
  const block = handle.closest('.slate-code_block')!
  const second = screen.getByText('second paragraph').closest('.slate-p')!
  stubLayout([
    [first, 0, 20],
    [block, 20, 40],
    [second, 60, 20],
  ])
  return { handle, block, second, markdown: () => ref.current?.getMarkdown() ?? '' }
}

afterEach(() => {
  vi.restoreAllMocks()
})

describe('DndScope', () => {
  it('does not re-render the dnd-kit provider when only its children change', () => {
    const view = (n: number) => (
      <DndScope>
        <span>{n}</span>
      </DndScope>
    )
    const { rerender } = render(view(0))
    const mounted = dndRenders.count
    for (let n = 1; n <= 5; n++) rerender(view(n))
    expect(screen.getByText('5')).toBeTruthy()
    expect(dndRenders.count).toBe(mounted)
  })

  it('commits a change of its children once', () => {
    let commits = 0
    const view = (n: number) => (
      <Profiler id="scope" onRender={() => commits++}>
        <DndScope>
          <span>{n}</span>
        </DndScope>
      </Profiler>
    )
    const { rerender } = render(view(0))
    commits = 0
    rerender(view(1))
    expect(screen.getByText('1')).toBeTruthy()
    expect(commits).toBe(1)
  })

  it('mounts several scopes at once, under StrictMode, without throwing', () => {
    expect(() =>
      render(
        <StrictMode>
          <DndScope>{null}</DndScope>
          <DndScope>{null}</DndScope>
        </StrictMode>,
      ),
    ).not.toThrow()
  })

  it('drags an attachment by its handle below a later paragraph: drop line while dragging, moved on release', async () => {
    const { handle, block, second, markdown } = await renderDocument()

    fireEvent.pointerDown(handle, { clientX: 5, clientY: 30, button: 0, isPrimary: true })
    fireEvent.pointerMove(document, { clientX: 5, clientY: 70 })
    fireEvent.pointerMove(document, { clientX: 5, clientY: 75 })

    expect(block.className).toContain('opacity-50')
    expect(second.querySelector('.-bottom-px')).not.toBeNull()

    fireEvent.pointerUp(document, { clientX: 5, clientY: 75 })

    await waitFor(() => {
      const text = markdown()
      expect(text.indexOf('second paragraph')).toBeLessThan(text.indexOf('text-attachment'))
    })
    expect(document.querySelector('.-top-px, .-bottom-px')).toBeNull()
    expect(document.querySelector('.slate-code_block')?.className).not.toContain('opacity-50')
  })

  it.each([
    ['released where it already is', 62, true],
    ['pressed without enough movement to start a drag', 31, false],
  ])('leaves the document unchanged when %s', async (_, y, dragging) => {
    const { handle, block, second, markdown } = await renderDocument()
    const before = markdown()

    fireEvent.pointerDown(handle, { clientX: 5, clientY: 30, button: 0, isPrimary: true })
    fireEvent.pointerMove(document, { clientX: 6, clientY: y })

    expect(block.className.includes('opacity-50')).toBe(dragging)
    expect(second.querySelector('.-top-px, .-bottom-px')).toBeNull()
    fireEvent.pointerUp(document, { clientX: 6, clientY: y })

    expect(markdown()).toBe(before)
  })
})
