import { act, fireEvent, render, screen, within } from '@testing-library/react'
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

describe('useRowDrag, on the phone’s thread list', () => {
  const OPEN = { before: true, after: true, into: true }
  const SHUT = { before: false, after: false, into: false }
  const rowEl = (label: string) =>
    screen.getAllByText(label)[0]!.closest<HTMLElement>('[data-sidebar-row-id]')!
  const touch = (y: number) => ({ touches: [{ clientX: 40, clientY: y }] })
  const released = (y: number) => ({ changedTouches: [{ clientX: 40, clientY: y }] })
  const wait = (ms: number) => act(() => vi.advanceTimersByTime(ms))
  const postedOf = (type: string) => expect.objectContaining({ type })

  const boxed = (target: HTMLElement) =>
    vi
      .spyOn(target, 'getBoundingClientRect')
      .mockReturnValue(DOMRect.fromRect({ x: 0, y: 100, width: 300, height: 40 }))

  const dropOf = (subjectId: string, id: string, modes: typeof OPEN) => ({
    ...snapshot,
    drop: { subjectId, targets: { [id]: { modes, band: 0.3 } } },
  })

  const dragOnto = (finger: number, modes: typeof OPEN) => {
    const held = rowEl('Ask about tax')
    const target = rowEl('Standalone')
    boxed(target)
    document.elementsFromPoint = () => [target]
    fireEvent.touchStart(held, touch(10))
    wait(260)
    fireEvent.touchMove(held, touch(finger))
    expect(posted).toHaveBeenCalledWith({ type: 'rowDrag', active: true })
    expect(posted).toHaveBeenCalledWith({ type: 'dragRow', rowId: 'c-thread' })
    push(dropOf('c-thread', 'c-root', modes))
    fireEvent.touchMove(held, touch(finger + 1))
    fireEvent.touchEnd(held, released(finger + 1))
    expect(posted).toHaveBeenCalledWith({ type: 'rowDrag', active: false })
  }

  const menu = {
    id: 'rename',
    title: 'Rename',
    icon: 'PencilSimpleLine',
    destructive: false,
    enabled: true,
    confirm: null,
  }

  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it.each([
    [104, 'before'],
    [120, 'into'],
    [136, 'after'],
  ])('moves a held row to where it is dropped, at %i: %s', (finger, position) => {
    render(<MobileSidebarPage />)
    push(snapshot)
    dragOnto(finger, OPEN)
    expect(posted).toHaveBeenCalledWith({
      type: 'moveRow',
      rowId: 'c-thread',
      targetId: 'c-root',
      position,
    })
  })

  it('moves nothing where the drop rules refuse it', () => {
    render(<MobileSidebarPage />)
    push(snapshot)
    dragOnto(131, SHUT)
    expect(posted).not.toHaveBeenCalledWith(postedOf('moveRow'))
    expect(posted).toHaveBeenCalledWith({ type: 'dragRow', rowId: null })
  })

  it('asks the shell for the row’s menu when the finger is held still', () => {
    render(<MobileSidebarPage />)
    push({ ...snapshot, actions: { 'c-thread': [menu] } })
    const held = rowEl('Ask about tax')
    fireEvent.touchStart(held, touch(10))
    wait(260)
    expect(posted).not.toHaveBeenCalledWith(postedOf('rowMenu'))
    wait(260)
    fireEvent.touchMove(held, touch(13))
    fireEvent.touchEnd(held, released(13))
    expect(posted.mock.calls.filter(([m]) => m.type === 'rowMenu')).toEqual([
      [
        {
          type: 'rowMenu',
          rowId: 'c-thread',
          rect: { x: 0, y: 0, width: 0, height: 0 },
          actions: [menu],
        },
      ],
    ])
    expect(posted).not.toHaveBeenCalledWith(postedOf('rowDrag'))
    expect(posted).not.toHaveBeenCalledWith(postedOf('dragRow'))
  })

  it.each([
    ['a hold that moved into a drag', 40, 260, true],
    ['a tap released before the hold', 10, 100, false],
  ])('opens no menu for %s', (_, finger, held, dragged) => {
    render(<MobileSidebarPage />)
    push(snapshot)
    const row = rowEl('Ask about tax')
    fireEvent.touchStart(row, touch(10))
    wait(held)
    fireEvent.touchMove(row, touch(finger))
    if (!dragged) fireEvent.touchEnd(row, released(finger))
    wait(600)
    expect(posted).not.toHaveBeenCalledWith(postedOf('rowMenu'))
    expect(posted.mock.calls.some(([m]) => m.type === 'rowDrag')).toBe(dragged)
  })

  describe('an Active row', () => {
    const pushActive = () => {
      render(<MobileSidebarPage />)
      push({ ...snapshot, active: [{ id: 'c-thread' }], actions: { 'c-thread': [menu] } })
      return within(screen.getByRole('region', { name: 'Active' })).getByText('Ask about tax')
    }

    it('asks for the same menu as its tree row when held still', () => {
      const held = pushActive()
      fireEvent.touchStart(held, touch(10))
      wait(260)
      wait(260)
      fireEvent.touchEnd(held, released(10))
      expect(posted).toHaveBeenCalledWith(
        expect.objectContaining({ type: 'rowMenu', rowId: 'c-thread', actions: [menu] }),
      )
    })

    it('never lifts: a moving hold opens no menu and drags nothing', () => {
      const held = pushActive()
      fireEvent.touchStart(held, touch(10))
      wait(260)
      fireEvent.touchMove(held, touch(40))
      wait(600)
      expect(posted).not.toHaveBeenCalledWith(postedOf('rowMenu'))
      expect(posted).not.toHaveBeenCalledWith(postedOf('rowDrag'))
    })
  })
})
