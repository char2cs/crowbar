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

const buildReadout: NonNullable<NativeSidebar['readout']> = {
  lines: {
    build: 'nightly 10-26 10:38',
    net: 'net ok',
    reconnects: '',
    stats: '120fps 10ms',
    netWarn: false,
  },
  net: 'ok',
  hosts: [{ name: 'homelab', net: 'ok' }],
}

const push = (next: NativeSidebar) => act(() => (window as Receiver).__crowbarSidebar!(next))

beforeEach(() => {
  posted.mockClear()
  ;(window as Shell).webkit = { messageHandlers: { sidebar: { postMessage: posted } } }
})
afterEach(() => {
  delete (window as Shell).webkit
})

describe('MobileSidebarPage', () => {
  it('draws every row at the same height and title size', () => {
    render(<MobileSidebarPage />)
    push(snapshot)
    const items = screen.getAllByRole('button').filter((el) => el.dataset.sidebarRowId)
    expect(items).toHaveLength(4)
    expect(new Set(items.map((el) => el.style.height))).toEqual(new Set(['40px']))
    expect(new Set(items.map((el) => el.style.fontSize))).toEqual(new Set(['16px']))
  })

  it('draws every row’s mark at one size', () => {
    render(<MobileSidebarPage />)
    push(snapshot)
    const marks = screen
      .getAllByRole('button')
      .filter((el) => el.dataset.sidebarRowId)
      .map((el) => el.querySelector<HTMLElement>('span[class*="inline-flex"]')!)
    expect(new Set(marks.map((el) => el.style.width)).size).toBe(1)
  })

  it('draws the project header larger than a row, with a touch-sized target', () => {
    render(<MobileSidebarPage />)
    push(snapshot)
    const header = screen.getByTestId('sidebar-project-switcher')
    expect(parseInt(header.style.height)).toBeGreaterThanOrEqual(44)
    expect(parseInt(header.style.height)).toBeGreaterThan(
      parseInt(screen.getByRole('button', { name: 'Ideas' }).style.height),
    )
  })

  it('indents a folder’s children one touch step', () => {
    render(<MobileSidebarPage />)
    push(snapshot)
    const indent = (label: string) =>
      screen.getByRole('button', { name: label }).parentElement!.parentElement!.style
        .marginInlineStart
    expect(indent('Ideas')).toBe('0px')
    expect(indent('Fix pricing')).toBe('16px')
    expect(indent('Standalone')).toBe('0px')
  })

  it('appends the running chats below the tree, under a divider that counts them', () => {
    render(<MobileSidebarPage />)
    push({ ...snapshot, active: [{ id: 'c-thread' }] })
    const section = screen.getByRole('region', { name: 'Active' })
    expect(within(section).getByText('Ask about tax')).toBeVisible()
    expect(within(section).queryByRole('heading')).not.toBeInTheDocument()
    expect(section.firstElementChild).toHaveAttribute('role', 'separator')
    expect(section.firstElementChild).toHaveTextContent('Active · 1')
    const tree = screen.getByText('Ideas')
    expect(tree.compareDocumentPosition(section) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
  })

  it.each([
    [[{ id: 'c-thread' }], 'Active · 1'],
    [[{ id: 'c-thread' }, { id: 'c-pricing' }], 'Active · 2'],
  ])('counts every running chat in the divider’s label: %j', (active, label) => {
    render(<MobileSidebarPage />)
    push({ ...snapshot, active })
    const section = screen.getByRole('region', { name: 'Active' })
    expect(section.firstElementChild).toHaveTextContent(label)
  })

  it('draws no Active section while nothing runs', () => {
    render(<MobileSidebarPage />)
    push(snapshot)
    expect(screen.queryByRole('region', { name: 'Active' })).not.toBeInTheDocument()
  })

  it('draws the shell’s build readout on the page', () => {
    render(<MobileSidebarPage />)
    push({ ...snapshot, readout: buildReadout })
    const readout = screen.getByText('120fps 10ms').parentElement!
    expect(readout.textContent).toBe('nightly 10-26 10:38  net ok  homelab ok120fps 10ms')
    push(snapshot)
    expect(screen.queryByText('120fps 10ms')).not.toBeInTheDocument()
  })

  it('asks the shell for the sidebar once it can draw it', () => {
    render(<MobileSidebarPage />)
    expect(posted).toHaveBeenCalledWith({ type: 'sidebarReady' })
  })

  it('draws the pushed project, its host and its tree', () => {
    render(<MobileSidebarPage />)
    push(snapshot)
    expect(screen.getByTestId('active-project-name')).toHaveTextContent('Crowbar Seed')
    expect(screen.getByRole('button', { name: /host settings: dockerlab, online/i })).toBeVisible()
    const tree = screen.getByRole('navigation', { name: 'Chats' })
    for (const label of ['Ideas', 'Fix pricing', 'Ask about tax', 'Standalone'])
      expect(within(tree).getByText(label)).toBeInTheDocument()
  })

  it('leaves a folded folder’s children out', () => {
    render(<MobileSidebarPage />)
    push({ ...snapshot, collapsed: ['f-ideas'] })
    expect(screen.queryByText('Ask about tax')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Ideas' })).toHaveAttribute('aria-expanded', 'false')
  })

  it('opens a thread and folds a folder from the row, and opens Settings from the header', () => {
    render(<MobileSidebarPage />)
    push(snapshot)
    fireEvent.click(screen.getByText('Ask about tax'))
    expect(posted).toHaveBeenCalledWith({ type: 'selectRow', id: 'c-thread' })
    fireEvent.click(screen.getByRole('button', { name: 'Ideas' }))
    expect(posted).toHaveBeenCalledWith({ type: 'toggleFold', id: 'f-ideas' })
    expect(posted).not.toHaveBeenCalledWith({ type: 'selectRow', id: 'f-ideas' })
    fireEvent.click(screen.getByRole('button', { name: /host settings/i }))
    expect(posted).toHaveBeenCalledWith({ type: 'openSettings' })
  })

  it('draws the project icon it is handed', () => {
    const icon = 'data:image/png;base64,iVBORw=='
    render(<MobileSidebarPage />)
    push({ ...snapshot, projects: [{ ...snapshot.projects[0], avatarUrl: icon }] })
    expect(document.querySelectorAll(`img[src="${icon}"]`).length).toBe(1)
  })

  it('has no host control, even with two hosts', () => {
    render(<MobileSidebarPage />)
    push({
      ...snapshot,
      hosts: [
        { id: 'h1', name: 'dockerlab', state: 'up' },
        { id: 'h2', name: 'studio', state: 'down' },
      ],
    })
    expect(screen.queryByTestId('sidebar-host-picker')).toBeNull()
  })

  it('draws a row’s subtitle and lock glyph, and none without decorations', () => {
    render(<MobileSidebarPage />)
    const subtitle = [{ text: 'fix/pricing', tone: 'muted' as const, mono: true }]
    const badges = [{ icon: 'lock-fill', tone: 'neutral' as const, lead: true }]
    const [folder, ...rest] = snapshot.rows
    push(snapshot)
    expect(screen.queryByText('fix/pricing')).not.toBeInTheDocument()
    expect(screen.queryByTestId('row-glyph-lock-fill')).not.toBeInTheDocument()
    push({ ...snapshot, rows: [{ ...folder!, subtitle }, ...rest] })
    expect(screen.getByText('fix/pricing')).toBeVisible()
    push({ ...snapshot, rows: [{ ...folder!, subtitle, badges }, ...rest] })
    expect(screen.getByTestId('row-glyph-lock-fill')).toBeInTheDocument()
  })

  describe('dragging a row', () => {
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

    it('lifts the held row onto the opaque control surface and drops under the copy', () => {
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
})
