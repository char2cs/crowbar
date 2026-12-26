import { describe, expect, it, vi } from 'vitest'
import {
  TABLE_DEFAULT_COLUMN_WIDTH,
  columnBoundaryOffset,
  columnWidthAt,
  commitTableResize,
  pointerPosition,
  previewTableResize,
} from '@/components/ui/table/resize/table-resize-apply'
import type { TableResizeDragState } from '@/components/ui/table/resize/state/table-resize-drag-state'
import type { TableResizeEnv } from '@/components/ui/table/resize/state/table-resize-env'

function makeEnv(overrides: Partial<TableResizeEnv> = {}) {
  const env: TableResizeEnv = {
    colSizes: { current: [100, 120, 140] },
    commit: { colSize: vi.fn(), marginLeft: vi.fn(), rowSize: vi.fn() },
    controlColumnWidth: 8,
    deferColumnResize: false,
    deferredIndicator: { hide: vi.fn(), showAt: vi.fn() },
    hoverIndicator: { hide: vi.fn(), showAt: vi.fn() },
    minColumnWidth: 40,
    override: { colSize: vi.fn(), marginLeft: vi.fn(), rowSize: vi.fn() },
    ...overrides,
  }

  return env
}

function makeDrag(overrides: Partial<TableResizeDragState> = {}): TableResizeDragState {
  return {
    colIndex: 0,
    direction: 'right',
    initialPosition: 200,
    initialSize: 100,
    marginLeft: 0,
    rowIndex: 0,
    ...overrides,
  }
}

function pointerAt(clientX: number, clientY: number) {
  return { clientX, clientY } as PointerEvent
}

describe('pointerPosition', () => {
  it.each([
    ['bottom', 7, 9, 9],
    ['right', 7, 9, 7],
    ['left', 7, 9, 7],
  ] as const)('reads the axis for %s', (direction, clientX, clientY, expected) => {
    expect(pointerPosition(direction, { clientX, clientY })).toBe(expected)
  })
})

describe('columnWidthAt', () => {
  it.each([
    [0, 100],
    [2, 140],
    [5, TABLE_DEFAULT_COLUMN_WIDTH],
  ])('column %i is %i wide', (colIndex, width) => {
    expect(columnWidthAt(makeEnv(), colIndex)).toBe(width)
  })
})

describe('columnBoundaryOffset', () => {
  it.each([
    [0, 100, 108],
    [1, 120, 228],
    [2, 140, 368],
  ])('column %i with width %i ends at %i', (colIndex, width, offset) => {
    expect(columnBoundaryOffset(makeEnv(), colIndex, width)).toBe(offset)
  })
})

describe('previewTableResize', () => {
  it('previews a bottom drag as a row size override', () => {
    const env = makeEnv()

    previewTableResize(
      env,
      makeDrag({ direction: 'bottom', initialSize: 30, rowIndex: 2 }),
      pointerAt(0, 215),
    )

    expect(env.override.rowSize).toHaveBeenCalledWith(2, 45)
  })

  it('previews a right drag by moving width between neighbours', () => {
    const env = makeEnv()

    previewTableResize(env, makeDrag(), pointerAt(210, 0))

    expect(env.override.colSize).toHaveBeenCalledWith(0, 110)
    expect(env.override.colSize).toHaveBeenCalledWith(1, 110)
    expect(env.hoverIndicator.showAt).toHaveBeenCalledWith(118)
  })

  it('stops a right drag at the minimum column width', () => {
    const env = makeEnv()

    previewTableResize(env, makeDrag(), pointerAt(-500, 0))

    expect(env.override.colSize).toHaveBeenCalledWith(0, 40)
    expect(env.override.colSize).toHaveBeenCalledWith(1, 180)
  })

  it('leaves the last column without a neighbour to adjust', () => {
    const env = makeEnv()

    previewTableResize(env, makeDrag({ colIndex: 2, initialSize: 140 }), pointerAt(220, 0))

    expect(env.override.colSize).toHaveBeenCalledTimes(1)
    expect(env.override.colSize).toHaveBeenCalledWith(2, 160)
  })

  it('previews a left drag as a margin and width change', () => {
    const env = makeEnv()

    previewTableResize(env, makeDrag({ direction: 'left' }), pointerAt(220, 0))

    expect(env.override.marginLeft).toHaveBeenCalledWith(20)
    expect(env.override.colSize).toHaveBeenCalledWith(0, 80)
    expect(env.hoverIndicator.showAt).toHaveBeenCalledWith(28)
  })

  it.each([['left'], ['right']] as const)(
    'only moves the deferred indicator while resizing is deferred (%s)',
    (direction) => {
      const env = makeEnv({ deferColumnResize: true })

      previewTableResize(env, makeDrag({ direction }), pointerAt(230, 0))

      expect(env.deferredIndicator.showAt).toHaveBeenCalledTimes(1)
      expect(env.hoverIndicator.showAt).not.toHaveBeenCalled()
      expect(env.override.colSize).not.toHaveBeenCalled()
      expect(env.override.marginLeft).not.toHaveBeenCalled()
    },
  )
})

describe('commitTableResize', () => {
  it('commits a bottom drag as a row size', () => {
    const env = makeEnv()

    commitTableResize(
      env,
      makeDrag({ direction: 'bottom', initialSize: 30, rowIndex: 1 }),
      pointerAt(0, 190),
    )

    expect(env.commit.rowSize).toHaveBeenCalledWith(1, 20)
  })

  it('commits a right drag to both neighbouring columns', () => {
    const env = makeEnv()

    commitTableResize(env, makeDrag(), pointerAt(215, 0))

    expect(env.commit.colSize).toHaveBeenNthCalledWith(1, 0, 115)
    expect(env.commit.colSize).toHaveBeenNthCalledWith(2, 1, 105)
  })

  it('commits a left drag as margin and width', () => {
    const env = makeEnv()

    commitTableResize(env, makeDrag({ direction: 'left' }), pointerAt(225, 0))

    expect(env.commit.marginLeft).toHaveBeenCalledWith(25)
    expect(env.commit.colSize).toHaveBeenCalledWith(0, 75)
  })

  it('never lets a left drag push the margin below zero', () => {
    const env = makeEnv()

    commitTableResize(env, makeDrag({ direction: 'left' }), pointerAt(-900, 0))

    expect(env.commit.marginLeft).toHaveBeenCalledWith(0)
    expect(env.commit.colSize).toHaveBeenCalledWith(0, 100)
  })
})
