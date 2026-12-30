import { act, renderHook } from '@testing-library/react'
import type { DragEvent } from 'react'
import { beforeEach, describe, expect, it } from 'vitest'
import { usePaneDropHandlers } from '@/features/panes/hooks/use-pane-drop-handlers'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'

const dragOf = (...types: string[]) =>
  ({
    dataTransfer: { types, dropEffect: 'none' },
    preventDefault: () => {},
    stopPropagation: () => {},
  }) as unknown as DragEvent

describe('usePaneDropHandlers', () => {
  beforeEach(() => resetWindowPaneStoreForTests())

  it.each([
    ['a tab', ['application/tab-data'], { isDragOver: true, isTabDragOver: true }],
    ['text', ['text/plain'], { isDragOver: true, isTabDragOver: false }],
    ['a file of the computer', ['Files'], { isDragOver: false, isTabDragOver: false }],
  ])('answers %s dragged over the pane', (_name, types, expected) => {
    const { result } = renderHook(() => usePaneDropHandlers(ROOT_PANE_ID))
    act(() => result.current.handleDragOver(dragOf(...types)))
    expect(result.current).toMatchObject(expected)
  })
})
