import { fireEvent } from '@testing-library/react'
import type { PlateEditor } from 'platejs/react'
import { describe, expect, it } from 'vitest'
import { TABLE_VALUE, renderTable } from '@/__tests__/__fixtures__/plate/table-editor'

const MERGED_VALUE = [
  {
    type: 'table',
    children: [
      {
        type: 'tr',
        children: [
          {
            type: 'td',
            background: 'rgb(255, 0, 0)',
            colSpan: 2,
            children: [{ type: 'p', children: [{ text: 'wide' }] }],
          },
        ],
      },
    ],
  },
]

function cellWithText(container: HTMLElement, text: string) {
  return [...container.querySelectorAll('td')].find((cell) => cell.textContent === text) as Element
}

function handlesOf(cell: Element) {
  return cell.querySelectorAll('[contenteditable=false] > div')
}

describe('TableCellElement', () => {
  it.each([
    [false, 3],
    [true, 0],
  ])('with readOnly=%s renders %i resize handles in the first cell', (readOnly, count) => {
    const { container } = renderTable({ readOnly })

    expect(handlesOf(container.querySelector('th') as Element)).toHaveLength(count)
  })

  it('exposes its id and spans as attributes', () => {
    const { container } = renderTable({ readOnly: true, value: MERGED_VALUE as never })
    const cell = container.querySelector('td') as HTMLElement

    expect(cell.getAttribute('colspan')).toBe('2')
    expect(cell.getAttribute('rowspan')).toBe('1')
  })

  it('spans the width of every column it covers', () => {
    const { container } = renderTable({ readOnly: true, value: MERGED_VALUE as never })
    const cell = container.querySelector('td') as HTMLElement

    expect(cell.style.minWidth).toBe('calc(var(--table-col-0, 120px) + var(--table-col-1, 120px))')
  })

  it('carries its background colour into a style variable', () => {
    const { container } = renderTable({ readOnly: true, value: MERGED_VALUE as never })
    const cell = container.querySelector('td') as HTMLElement

    expect(cell.style.getPropertyValue('--cellBackground')).toBe('rgb(255, 0, 0)')
  })

  it('marks the row being resized while a handle is dragged', () => {
    const { container } = renderTable()
    const handle = handlesOf(cellWithText(container, 'C'))[0] as Element

    fireEvent.pointerDown(handle, { clientX: 10 })

    expect(container.querySelectorAll('tr')[1]?.dataset.tableResizing).toBe('true')
    fireEvent.pointerUp(window)
    expect(container.querySelectorAll('tr')[1]?.dataset.tableResizing).toBeUndefined()
  })

  it('writes the dragged width into the editor on release', () => {
    let editor: PlateEditor | undefined
    const { container } = renderTable({
      onEditor: (instance) => (editor = instance),
      value: TABLE_VALUE,
    })
    const handle = handlesOf(container.querySelectorAll('th')[0] as Element)[0] as Element

    fireEvent.pointerDown(handle, { clientX: 100 })
    fireEvent.pointerMove(window, { clientX: 130 })
    fireEvent.pointerUp(window, { clientX: 130 })

    expect((editor?.children[0] as { colSizes?: number[] }).colSizes).toEqual([150, 90])
  })
})
