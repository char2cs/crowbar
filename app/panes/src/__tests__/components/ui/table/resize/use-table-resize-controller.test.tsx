import { fireEvent, renderHook } from '@testing-library/react'
import type { PlateEditor } from 'platejs/react'
import { describe, expect, it } from 'vitest'
import { renderTable } from '@/__tests__/__fixtures__/plate/table-editor'
import { useTableResizeContext } from '@/components/ui/table/resize/use-table-resize-controller'

function headerHandles(container: HTMLElement, index: number) {
  const cell = container.querySelectorAll('th')[index] as Element

  return [...cell.querySelectorAll('[contenteditable=false] > div')]
}

function indicators(container: HTMLElement) {
  const wrapper = container.querySelector('table')?.parentElement as HTMLElement

  return { drag: wrapper.children[0] as HTMLElement, hover: wrapper.children[1] as HTMLElement }
}

function tableOf(editor: PlateEditor | undefined) {
  return editor?.children[0] as { colSizes?: number[]; marginLeft?: number }
}

describe('useTableResizeContext', () => {
  it('refuses to run outside a table', () => {
    expect(() => renderHook(() => useTableResizeContext())).toThrow('TableResizeContext is missing')
  })
})

describe('useTableResizeController', () => {
  it('shows the hover indicator while a handle is hovered', () => {
    const { container } = renderTable()
    const [right] = headerHandles(container, 0)

    fireEvent.pointerEnter(right as Element)
    expect(indicators(container).hover.style.display).toBe('block')

    fireEvent.pointerLeave(right as Element)
    expect(indicators(container).hover.style.display).toBe('none')
  })

  it('moves the drag indicator and hides the hover one while dragging', () => {
    const { container } = renderTable()
    const [right] = headerHandles(container, 0)

    fireEvent.pointerDown(right as Element, { clientX: 100 })
    fireEvent.pointerMove(window, { clientX: 120 })

    expect(indicators(container).hover.style.display).toBe('block')
    fireEvent.pointerUp(window, { clientX: 120 })
    expect(indicators(container).hover.style.display).toBe('none')
  })

  it.each([
    [140, [160, 80]],
    [-400, [48, 192]],
  ])('commits a right drag to %i as column sizes', (to, sizes) => {
    let editor: PlateEditor | undefined
    const { container } = renderTable({ onEditor: (instance) => (editor = instance) })
    const [right] = headerHandles(container, 0)

    fireEvent.pointerDown(right as Element, { clientX: 100 })
    fireEvent.pointerMove(window, { clientX: to })
    fireEvent.pointerUp(window, { clientX: to })

    expect(tableOf(editor).colSizes).toEqual(sizes)
  })

  it('commits a left drag as a margin', () => {
    let editor: PlateEditor | undefined
    const { container } = renderTable({ onEditor: (instance) => (editor = instance) })
    const left = headerHandles(container, 0)[2]

    fireEvent.pointerDown(left as Element, { clientX: 50 })
    fireEvent.pointerUp(window, { clientX: 70 })

    expect(tableOf(editor).marginLeft).toBe(20)
  })

  it('stops listening once the drag ended', () => {
    let editor: PlateEditor | undefined
    const { container } = renderTable({ onEditor: (instance) => (editor = instance) })
    const [right] = headerHandles(container, 0)

    fireEvent.pointerDown(right as Element, { clientX: 100 })
    fireEvent.pointerUp(window, { clientX: 100 })
    const sizes = tableOf(editor).colSizes
    fireEvent.pointerUp(window, { clientX: 200 })

    expect(tableOf(editor).colSizes).toEqual(sizes)
  })

  it('ends the drag when the pointer is cancelled', () => {
    const { container } = renderTable()
    const [right] = headerHandles(container, 0)

    fireEvent.pointerDown(right as Element, { clientX: 100 })
    fireEvent.pointerCancel(window)

    expect(container.querySelector('tr[data-table-resizing]')).toBeNull()
  })
})
