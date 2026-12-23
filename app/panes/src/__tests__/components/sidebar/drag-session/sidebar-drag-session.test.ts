import type { PointerEvent } from 'react'
import { act } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { SidebarDragSession } from '@/components/sidebar/drag-session/sidebar-drag-session'
import type { SidebarDragView } from '@/components/sidebar/drag/sidebar-drag-view'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import {
  ROW_H,
  SIDEBAR_DRAG_THRESHOLD_PX,
  baseRow,
  makeRow,
  move,
  press,
  release,
  renderDrag,
  setUpDragHarness,
} from '@/__tests__/components/sidebar/test-support/drag-harness'

const THRESHOLD_PX = 8

const row: SidebarRow = {
  id: 'chat-1',
  kind: 'chat',
  parentId: null,
  order: 0,
  label: 'chat',
  workspaceId: null,
  working: false,
  hasView: false,
}

function spyView() {
  return {
    startDragging: vi.fn(),
    stopDragging: vi.fn(),
    setDraggingIds: vi.fn(),
    setNestTargetId: vi.fn(),
    setPaneHit: vi.fn(),
    setGhostRows: vi.fn(),
  } satisfies SidebarDragView
}

function newSession() {
  const view = spyView()
  const options = {
    scrollRef: { current: null },
    subjectsFor: () => [row],
    onDrop: vi.fn(),
    onPaneDrop: vi.fn(),
  }
  const session = new SidebarDragSession({ current: options }, view)
  return { session, view, options, stop: session.attach() }
}

function pressSession(session: SidebarDragSession, button: number) {
  const target = document.createElement('div')
  document.body.appendChild(target)
  session.pointerDown(row, {
    button,
    clientX: 0,
    clientY: 0,
    pointerId: 1,
    currentTarget: target,
  } as unknown as PointerEvent)
}

function moveTo(x: number) {
  window.dispatchEvent(new MouseEvent('pointermove', { clientX: x, clientY: 0, buttons: 1 }))
}

let stopListening: (() => void) | null = null

beforeEach(() => {
  document.elementsFromPoint = () => []
})

afterEach(() => {
  stopListening?.()
  stopListening = null
  document.body.replaceChildren()
})

describe('SidebarDragSession', () => {
  it.each([
    {
      name: 'a primary press moved past the threshold',
      button: 0,
      travel: THRESHOLD_PX + 1,
      dragging: true,
    },
    {
      name: 'a primary press moved within the threshold',
      button: 0,
      travel: THRESHOLD_PX,
      dragging: false,
    },
    {
      name: 'a secondary press moved past the threshold',
      button: 2,
      travel: THRESHOLD_PX + 20,
      dragging: false,
    },
  ])('$name', ({ button, travel, dragging }) => {
    const { session, view, stop } = newSession()
    stopListening = stop
    pressSession(session, button)
    moveTo(travel)
    expect(view.startDragging).toHaveBeenCalledTimes(dragging ? 1 : 0)
  })

  it('ends the drag and clears every published target on pointer up', () => {
    const { session, view, stop } = newSession()
    stopListening = stop
    pressSession(session, 0)
    moveTo(THRESHOLD_PX + 1)
    window.dispatchEvent(new MouseEvent('pointerup', { clientX: THRESHOLD_PX + 1, clientY: 0 }))
    expect(view.stopDragging).toHaveBeenCalledTimes(1)
    expect(view.setDraggingIds).toHaveBeenLastCalledWith([])
    expect(view.setGhostRows).toHaveBeenLastCalledWith(null)
  })
})

describe('the session behind the drag hook', () => {
  setUpDragHarness()

  describe('wheel-lock during a drag', () => {
    it('prevents wheel scrolling of the list while a drag is in flight', () => {
      const rowA = makeRow(baseRow, 0)
      const scroller = document.createElement('div')
      document.body.appendChild(scroller)
      const { result } = renderDrag({ scroller })

      press(result, baseRow, rowA)
      move(10, ROW_H + 2)
      expect(result.current.dragging).toBe(true)

      const wheelEvent = new WheelEvent('wheel', { cancelable: true })
      scroller.dispatchEvent(wheelEvent)
      expect(wheelEvent.defaultPrevented).toBe(true)

      release(10, ROW_H + 2)
    })

    it('stops blocking the wheel once the drag ends', () => {
      const rowA = makeRow(baseRow, 0)
      const scroller = document.createElement('div')
      document.body.appendChild(scroller)
      const { result } = renderDrag({ scroller })

      press(result, baseRow, rowA)
      move(10, ROW_H + 2)
      release(10, ROW_H + 2)

      const wheelEvent = new WheelEvent('wheel', { cancelable: true })
      scroller.dispatchEvent(wheelEvent)
      expect(wheelEvent.defaultPrevented).toBe(false)
    })

    it('never armed at all when the press never becomes a drag', () => {
      const rowA = makeRow(baseRow, 0)
      const scroller = document.createElement('div')
      document.body.appendChild(scroller)
      const { result } = renderDrag({ scroller })

      press(result, baseRow, rowA)
      move(10 + SIDEBAR_DRAG_THRESHOLD_PX - 1, 10)
      expect(result.current.dragging).toBe(false)

      const wheelEvent = new WheelEvent('wheel', { cancelable: true })
      scroller.dispatchEvent(wheelEvent)
      expect(wheelEvent.defaultPrevented).toBe(false)
    })
  })

  describe('selectstart guard recovery', () => {
    function selectstartBlocked(): boolean {
      const ev = new Event('selectstart', { cancelable: true })
      document.dispatchEvent(ev)
      return ev.defaultPrevented
    }

    it('a normal press+release arms the guard and then clears it', () => {
      const rowA = makeRow(baseRow, 0)
      const { result } = renderDrag()

      press(result, baseRow, rowA)
      expect(selectstartBlocked()).toBe(true)
      release(10, 10)
      expect(selectstartBlocked()).toBe(false)
    })

    it('a pointermove reporting the button already up ends an in-flight drag and clears the guard', () => {
      const rowA = makeRow(baseRow, 0)
      const { result } = renderDrag()

      press(result, baseRow, rowA)
      move(10, ROW_H + 2)
      expect(result.current.dragging).toBe(true)

      move(10, ROW_H + 2, 0)

      expect(result.current.dragging).toBe(false)
      expect(selectstartBlocked()).toBe(false)
    })

    it('a pointermove reporting the button already up before the drag threshold clears the pending press and the guard', () => {
      const rowA = makeRow(baseRow, 0)
      const { result } = renderDrag()

      press(result, baseRow, rowA)
      move(10, 10, 0)

      expect(result.current.dragging).toBe(false)
      expect(selectstartBlocked()).toBe(false)
    })

    it('the window losing focus mid-drag ends it and clears the guard', () => {
      const rowA = makeRow(baseRow, 0)
      const { result } = renderDrag()

      press(result, baseRow, rowA)
      move(10, ROW_H + 2)
      expect(result.current.dragging).toBe(true)

      act(() => {
        window.dispatchEvent(new Event('blur'))
      })

      expect(result.current.dragging).toBe(false)
      expect(selectstartBlocked()).toBe(false)
    })

    it('the window losing focus while still pending (below threshold) clears the guard', () => {
      const rowA = makeRow(baseRow, 0)
      const { result } = renderDrag()

      press(result, baseRow, rowA)
      act(() => {
        window.dispatchEvent(new Event('blur'))
      })

      expect(result.current.dragging).toBe(false)
      expect(selectstartBlocked()).toBe(false)
    })
  })
})
