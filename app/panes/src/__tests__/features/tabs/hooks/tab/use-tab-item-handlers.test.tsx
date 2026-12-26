import { renderHook } from '@testing-library/react'
import type { KeyboardEvent, MouseEvent } from 'react'
import { describe, it, expect, vi } from 'vitest'
import { useTabItemHandlers } from '@/features/tabs/hooks/tab/use-tab-item-handlers'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'

const buffer: EditorContent = {
  id: 'b1',
  type: 'editor',
  authority: 'workspace',
  path: '/p/bar.ts',
  name: 'bar.ts',
  isDirty: false,
  isVirtual: false,
  isPinned: false,
  isPreview: false,
  workspaceId: 'w1',
}

function setup() {
  const spies = {
    onSelect: vi.fn(),
    onDoubleClick: vi.fn(),
    onContextMenu: vi.fn(),
    onKeyDown: vi.fn(),
    onClose: vi.fn(),
  }
  const { result } = renderHook(() => useTabItemHandlers({ buffer, index: 3, ...spies }))
  return { spies, handlers: result.current }
}

const mouse = (button: number) => ({ button }) as MouseEvent
const key = { key: 'Enter' } as KeyboardEvent

describe('useTabItemHandlers', () => {
  it('selects the buffer on click', () => {
    const { spies, handlers } = setup()
    handlers.onClick()
    expect(spies.onSelect).toHaveBeenCalledWith(buffer)
  })

  it.each([
    ['onDoubleClick', 'onDoubleClick', mouse(0), buffer],
    ['onContextMenu', 'onContextMenu', mouse(2), buffer],
    ['onKeyDown', 'onKeyDown', key, 3],
  ] as const)('passes %s the buffer or index', (_name, name, event, extra) => {
    const { spies, handlers } = setup()
    ;(handlers[name] as (e: unknown) => void)(event)
    expect(spies[name]).toHaveBeenCalledWith(event, extra)
  })

  it.each([
    ['a middle click', 1, true],
    ['a primary click', 0, false],
  ])('closes the buffer on %s only when middle', (_name, button, closes) => {
    const { spies, handlers } = setup()
    handlers.onAuxClick(mouse(button))
    expect(spies.onClose.mock.calls).toEqual(closes ? [['b1']] : [])
  })
})
