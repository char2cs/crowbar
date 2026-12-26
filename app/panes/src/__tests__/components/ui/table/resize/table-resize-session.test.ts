import { afterEach, describe, expect, it, vi } from 'vitest'
import type { TableResizeEnv } from '@/components/ui/table/resize/state/table-resize-env'
import {
  beginTableResizeDrag,
  createTableResizeSession,
  listenForPointer,
  resetTableResizeSession,
} from '@/components/ui/table/resize/table-resize-session'

const env = {
  colSizes: { current: [100, 120] },
} as unknown as TableResizeEnv

function buildTable(heights: number[]) {
  const table = document.createElement('table')

  heights.forEach((height) => {
    const row = table.insertRow()
    row.getBoundingClientRect = () => ({ height }) as DOMRect
  })

  return table
}

function pointer(clientX: number, clientY: number) {
  return { clientX, clientY } as React.PointerEvent<HTMLDivElement>
}

describe('createTableResizeSession', () => {
  it('starts idle', () => {
    expect(createTableResizeSession()).toEqual({
      activeHandleKey: null,
      activeRow: null,
      cleanup: null,
      dragState: null,
      previewHandleKey: null,
    })
  })
})

describe('beginTableResizeDrag', () => {
  it.each([
    ['right', 1, { clientX: 55, clientY: 9 }, 55, 120],
    ['left', 0, { clientX: 31, clientY: 9 }, 31, 100],
    ['bottom', 1, { clientX: 55, clientY: 9 }, 9, 48],
  ] as const)('captures a %s drag', (direction, index, point, position, size) => {
    const session = createTableResizeSession()
    const table = buildTable([32, 48])

    beginTableResizeDrag(
      session,
      env,
      { marginLeft: 6, table },
      {
        event: pointer(point.clientX, point.clientY),
        options: { colIndex: index, direction, handleKey: 'k', rowIndex: 1 },
      },
    )

    expect(session.dragState).toEqual({
      colIndex: index,
      direction,
      initialPosition: position,
      initialSize: size,
      marginLeft: 6,
      rowIndex: 1,
    })
    expect(session.activeHandleKey).toBe('k')
    expect(session.activeRow).toBe(table.rows[1])
    expect(table.rows[1]?.dataset.tableResizing).toBe('true')
  })

  it('moves the resizing mark to the new row and runs the previous cleanup', () => {
    const session = createTableResizeSession()
    const table = buildTable([32, 48])
    const cleanup = vi.fn()
    const options = { colIndex: 0, direction: 'right', handleKey: 'k', rowIndex: 0 } as const

    beginTableResizeDrag(session, env, { marginLeft: 0, table }, { event: pointer(0, 0), options })
    session.cleanup = cleanup
    beginTableResizeDrag(
      session,
      env,
      { marginLeft: 0, table },
      { event: pointer(0, 0), options: { ...options, rowIndex: 1 } },
    )

    expect(table.rows[0]?.dataset.tableResizing).toBeUndefined()
    expect(table.rows[1]?.dataset.tableResizing).toBe('true')
    expect(cleanup).toHaveBeenCalledTimes(1)
  })

  it('works without a table', () => {
    const session = createTableResizeSession()

    beginTableResizeDrag(
      session,
      env,
      { marginLeft: 0, table: null },
      {
        event: pointer(0, 0),
        options: { colIndex: 0, direction: 'bottom', handleKey: 'k', rowIndex: 0 },
      },
    )

    expect(session.dragState?.initialSize).toBe(0)
    expect(session.activeRow).toBeNull()
  })
})

describe('resetTableResizeSession', () => {
  it('clears the drag, runs the cleanup and unmarks the row', () => {
    const session = createTableResizeSession()
    const table = buildTable([32])
    const cleanup = vi.fn()

    beginTableResizeDrag(
      session,
      env,
      { marginLeft: 0, table },
      {
        event: pointer(0, 0),
        options: { colIndex: 0, direction: 'right', handleKey: 'k', rowIndex: 0 },
      },
    )
    session.cleanup = cleanup
    session.previewHandleKey = 'p'
    resetTableResizeSession(session)

    expect(session).toEqual(createTableResizeSession())
    expect(cleanup).toHaveBeenCalledTimes(1)
    expect(table.rows[0]?.dataset.tableResizing).toBeUndefined()
  })
})

describe('listenForPointer', () => {
  afterEach(() => vi.restoreAllMocks())

  it.each([
    ['pointermove', 'move'],
    ['pointerup', 'end'],
    ['pointercancel', 'end'],
  ] as const)('routes %s to the %s handler until stopped', (type, handler) => {
    const onMove = vi.fn()
    const onEnd = vi.fn()
    const stop = listenForPointer(onMove, onEnd)

    window.dispatchEvent(new Event(type))
    stop()
    window.dispatchEvent(new Event(type))

    const expected = handler === 'move' ? onMove : onEnd
    expect(expected).toHaveBeenCalledTimes(1)
  })
})
