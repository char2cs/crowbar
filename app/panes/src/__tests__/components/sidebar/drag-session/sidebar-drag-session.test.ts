import type { PointerEvent } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { SidebarDragSession } from '@/components/sidebar/drag-session/sidebar-drag-session'
import type { SidebarDragView } from '@/components/sidebar/drag/sidebar-drag-view'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'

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

function press(session: SidebarDragSession, button: number) {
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
    press(session, button)
    moveTo(travel)
    expect(view.startDragging).toHaveBeenCalledTimes(dragging ? 1 : 0)
  })

  it('ends the drag and clears every published target on pointer up', () => {
    const { session, view, stop } = newSession()
    stopListening = stop
    press(session, 0)
    moveTo(THRESHOLD_PX + 1)
    window.dispatchEvent(new MouseEvent('pointerup', { clientX: THRESHOLD_PX + 1, clientY: 0 }))
    expect(view.stopDragging).toHaveBeenCalledTimes(1)
    expect(view.setDraggingIds).toHaveBeenLastCalledWith(new Set())
    expect(view.setGhostRows).toHaveBeenLastCalledWith(null)
  })
})
