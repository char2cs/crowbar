import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { BOTTOM_PANE_ID } from '@/features/panes/lib/pane-constants'
import {
  clearDropHover,
  endFileDrag,
  resolveDropTarget,
  setDropHover,
  setDropHoverAt,
  startFileDrag,
  useDragStore,
} from '@/features/panes/stores/drag-store'

const RECT = { left: 0, top: 0, width: 400, height: 300, right: 400, bottom: 300, x: 0, y: 0 }
const POINT = { x: 10, y: 150 }

function elementsAtPoint(stack: Element[]) {
  Object.defineProperty(document, 'elementsFromPoint', {
    value: () => stack,
    configurable: true,
  })
}

function paneContainer(paneId: string) {
  const node = document.createElement('div')
  node.dataset.paneId = paneId
  node.getBoundingClientRect = () => RECT as DOMRect
  return node
}

function tabBarStack() {
  const bar = document.createElement('div')
  bar.dataset.tabBarPaneId = 'p2'
  return [bar, paneContainer('p1')]
}

const paneStack = () => [paneContainer('p1')]

function trayStack() {
  const tray = document.createElement('div')
  tray.dataset.bottomPaneDropTarget = ''
  return [tray]
}

beforeEach(() => {
  endFileDrag()
  clearDropHover()
})
afterEach(() => {
  Reflect.deleteProperty(document, 'elementsFromPoint')
})

describe('file drag', () => {
  it('holds the dragged file from start to end', () => {
    startFileDrag({ path: '/a.ts', name: 'a.ts', isDir: false })
    expect(useDragStore.getState().file).toMatchObject({ path: '/a.ts' })
    endFileDrag()
    expect(useDragStore.getState().file).toBeNull()
  })
})

describe('drop hover', () => {
  it('records the pane and zone under the pointer, and clears them', () => {
    setDropHover({ paneId: 'p1', zone: 'left' })
    expect(useDragStore.getState().hover).toEqual({ paneId: 'p1', zone: 'left' })
    clearDropHover()
    expect(useDragStore.getState().hover).toEqual({ paneId: null, zone: null })
  })

  it('keeps the same hover object while the target is unchanged', () => {
    setDropHover({ paneId: 'p1', zone: 'left' })
    const before = useDragStore.getState().hover
    setDropHover({ paneId: 'p1', zone: 'left' })
    expect(useDragStore.getState().hover).toBe(before)
  })
})

describe('resolveDropTarget', () => {
  it('finds nothing when no element is under the pointer', () => {
    elementsAtPoint([])
    expect(resolveDropTarget(POINT)).toEqual({ paneId: null, zone: null })
  })

  it.each([
    [
      'a tab bar, which always means the middle of its pane',
      tabBarStack,
      { paneId: 'p2', zone: 'center' },
    ],
    [
      'a pane container and the zone of the pointer inside it',
      paneStack,
      { paneId: 'p1', zone: 'left' },
    ],
    ['the bottom tray drop target', trayStack, { paneId: BOTTOM_PANE_ID, zone: 'center' }],
  ])('names %s', (_, stack, expected) => {
    elementsAtPoint(stack())
    expect(resolveDropTarget(POINT)).toEqual(expected)
  })

  it('setDropHoverAt stores what the pointer resolves to', () => {
    elementsAtPoint([paneContainer('p1')])
    setDropHoverAt(POINT)
    expect(useDragStore.getState().hover).toEqual({ paneId: 'p1', zone: 'left' })
  })
})
