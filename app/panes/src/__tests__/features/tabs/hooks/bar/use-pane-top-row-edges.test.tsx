import { act, render } from '@testing-library/react'
import { beforeEach, describe, it, expect, vi } from 'vitest'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { usePaneTopRowEdges } from '@/features/tabs/hooks/bar/use-pane-top-row-edges'

class FakeResizeObserver {
  static instances: FakeResizeObserver[] = []
  constructor(private callback: ResizeObserverCallback) {
    FakeResizeObserver.instances.push(this)
  }
  observe() {}
  unobserve() {}
  disconnect() {}
  trigger() {
    this.callback([], this as unknown as ResizeObserver)
  }
}
vi.stubGlobal('ResizeObserver', FakeResizeObserver)

const BOX = { left: 300, right: 700, top: 100, width: 400, height: 44 }
const NO_BOX = { left: 0, right: 0, top: 0, width: 0, height: 0 }

beforeEach(() => {
  resetWindowPaneStoreForTests()
  windowPaneStore.getState().paneActions.setActiveProject('p1')
})

type Box = typeof BOX

class RowWorld {
  edges: { left?: boolean; top?: boolean } = {}
  rect: Box

  constructor(initial: Box) {
    this.rect = initial
    FakeResizeObserver.instances = []
  }

  attach = (rowRef: { current: HTMLDivElement | null }, el: HTMLDivElement | null) => {
    if (el) el.getBoundingClientRect = () => this.rect as DOMRect
    rowRef.current = el
  }

  moveRow(next: Box) {
    this.rect = next
  }

  setRect(next: Box) {
    this.rect = next
    const observer = FakeResizeObserver.instances[0]
    if (!observer) throw new Error('no observer')
    act(() => observer.trigger())
  }
}

function Probe({ world }: { world: RowWorld }) {
  const { rowRef, isAtLeftEdge, isAtTopEdge } = usePaneTopRowEdges()
  world.edges.left = isAtLeftEdge
  world.edges.top = isAtTopEdge
  return <div ref={(el) => world.attach(rowRef, el)} />
}

function mountRow(initial: Box) {
  const world = new RowWorld(initial)
  render(<Probe world={world} />)
  return world
}

describe('usePaneTopRowEdges', () => {
  it.each([
    [
      'keeps its last answer while the row has no box (a parked view)',
      [],
      { left: false, top: false },
    ],
    [
      'measures again once the row has a box back',
      [{ ...BOX, left: 4, top: 4 }],
      { left: true, top: true },
    ],
  ])('%s', (_name, later, expected) => {
    const row = mountRow(BOX)
    row.setRect(NO_BOX)

    later.forEach((box) => row.setRect(box))

    expect(row.edges).toEqual(expected)
  })

  it('re-measures when the view strip opens above it and moves it without resizing it', () => {
    const row = mountRow({ ...BOX, left: 4, top: 4 })
    expect(row.edges).toEqual({ left: true, top: true })

    row.moveRow({ ...BOX, left: 4, top: 48 })
    act(() => windowPaneStore.getState().paneActions.openChat('chat-1', { workspaceId: 'ws-1' }))

    expect(row.edges).toEqual({ left: true, top: false })
  })
})
