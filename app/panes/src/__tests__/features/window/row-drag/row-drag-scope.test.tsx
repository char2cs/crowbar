import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { MobileSidebarPage } from '@/features/window/components/mobile/mobile-sidebar-page'
import type { NativeSidebar } from '@/features/window/native-chrome/screen/native-sidebar'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import type { HostedSpace } from '@/core/entities/hosted-space'

type Shell = { webkit?: { messageHandlers: { sidebar: { postMessage: (m: unknown) => void } } } }
type Receiver = { __crowbarSidebar?: (snapshot: NativeSidebar) => void }

const posted = vi.fn()
const row = (over: Partial<SidebarRow> & { id: string; label: string }): SidebarRow => ({
  kind: 'chat',
  parentId: null,
  order: 0,
  workspaceId: 'ws-1',
  working: false,
  hasView: false,
  ...over,
})

const snapshot: NativeSidebar = {
  focusedChatId: 'c-pricing',
  activeProjectId: 'p1',
  projects: [{ id: 'p1', name: 'Crowbar Seed', hostId: 'h1' } as HostedSpace],
  hosts: [{ id: 'h1', name: 'dockerlab', state: 'up' }],
  rows: [
    row({ id: 'f-ideas', kind: 'folder', label: 'Ideas' }),
    row({ id: 'c-pricing', parentId: 'f-ideas', label: 'Fix pricing', hasView: true }),
    row({ id: 'c-thread', parentId: 'f-ideas', label: 'Ask about tax', order: 1 }),
    row({ id: 'c-root', label: 'Standalone', order: 1 }),
  ],
  active: [],
  collapsed: [],
  actions: {},
  drop: null,
  readout: null,
}

const push = (next: NativeSidebar) => act(() => (window as Receiver).__crowbarSidebar!(next))

beforeEach(() => {
  posted.mockClear()
  ;(window as Shell).webkit = { messageHandlers: { sidebar: { postMessage: posted } } }
})
afterEach(() => {
  delete (window as Shell).webkit
})

describe('RowDragScope', () => {
  const OPEN = { before: true, after: true, into: true }
  const rowEl = (label: string) =>
    screen.getAllByText(label)[0]!.closest<HTMLElement>('[data-sidebar-row-id]')!
  const touch = (y: number) => ({ touches: [{ clientX: 40, clientY: y }] })
  const released = (y: number) => ({ changedTouches: [{ clientX: 40, clientY: y }] })
  const wait = (ms: number) => act(() => vi.advanceTimersByTime(ms))

  const boxed = (target: HTMLElement) =>
    vi
      .spyOn(target, 'getBoundingClientRect')
      .mockReturnValue(DOMRect.fromRect({ x: 0, y: 100, width: 300, height: 40 }))

  const dropOf = (subjectId: string, id: string, modes: typeof OPEN) => ({
    ...snapshot,
    drop: { subjectId, targets: { [id]: { modes, band: 0.3 } } },
  })

  beforeEach(() => {
    vi.useFakeTimers()
    document.elementsFromPoint = () => []
  })
  afterEach(() => vi.useRealTimers())

  it('lifts a copy of the held row and drops on what is under it', () => {
    render(<MobileSidebarPage />)
    push(snapshot)
    const held = rowEl('Ask about tax')
    const target = rowEl('Standalone')
    boxed(target)
    fireEvent.touchStart(held, touch(10))
    wait(260)
    fireEvent.touchMove(held, touch(120))
    push(dropOf('c-thread', 'c-root', OPEN))
    const overlay = document.querySelector('[data-drag-overlay]')!
    const lifted = overlay.querySelector<HTMLElement>('[data-sidebar-row-id]')!
    document.elementsFromPoint = () => [lifted, target]
    fireEvent.touchMove(held, touch(121))
    fireEvent.touchEnd(held, released(121))
    expect(posted).toHaveBeenCalledWith(
      expect.objectContaining({ type: 'moveRow', rowId: 'c-thread', targetId: 'c-root' }),
    )
  })
})
