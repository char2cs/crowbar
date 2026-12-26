import { act, cleanup, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, vi, type Mock } from 'vitest'
import { createRef } from 'react'
import { useSidebarDrag } from '@/components/sidebar/drag-session/use-sidebar-drag'
import { PANE_DROP_ATTR } from '@/components/sidebar/drag/sidebar-drag-hover'
import type { SidebarPaneZone } from '@/components/sidebar/pane-hit/sidebar-pane-zone'
import type { DropMode } from '@/components/tree-dnd/drop-mode'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import { seedRepos } from '@/__tests__/__fixtures__/entities/sidebar-entities'

export const SIDEBAR_DRAG_THRESHOLD_PX = 8

export const ROW_H = 36
export const PANE_HIT_ATTR = 'data-pane-hit'

export function stubRect(el: Element, rect: Partial<DOMRect>) {
  const full = { top: 0, left: 0, right: 0, bottom: 0, width: 0, height: 0, x: 0, y: 0, ...rect }
  el.getBoundingClientRect = () => ({ ...full, toJSON: () => full }) as DOMRect
}

const ROW_KIND_ATTR: Record<string, string> = {
  branch: 'data-sidebar-branch-drop',
  folder: 'data-sidebar-folder-drop',
  chat: 'data-sidebar-chat-drop',
  workflow: 'data-sidebar-workflow-drop',
}

export const rowRegistry = new Map<string, SidebarRow>()

export function makeRow(
  row: SidebarRow,
  index: number,
  extra: { path?: string; expanded?: boolean; hasChildren?: boolean } = {},
) {
  rowRegistry.set(row.id, row)
  const el = document.createElement('div')
  el.setAttribute(ROW_KIND_ATTR[row.kind], row.id)
  el.setAttribute('data-sidebar-drop-parent', row.parentId ?? '')
  if (extra.path !== undefined) el.setAttribute('data-sidebar-path', extra.path)
  if (extra.expanded) el.setAttribute('data-sidebar-expanded', '')
  if (extra.hasChildren) el.setAttribute('data-sidebar-children', '')
  stubRect(el, {
    top: index * ROW_H,
    bottom: (index + 1) * ROW_H,
    left: 0,
    right: 200,
    width: 200,
    height: ROW_H,
  })
  document.body.appendChild(el)
  return el
}

export function rowRect(index: number, scrollTop: number): DOMRect {
  const top = index * ROW_H - scrollTop
  return { top, bottom: top + ROW_H, left: 0, right: 200, width: 200, height: ROW_H } as DOMRect
}

export function paneBox(left: number): Partial<DOMRect> {
  return { top: 100, bottom: 300, left, right: left + 200, width: 200, height: 200 }
}

export function makePane(paneId: string, rect: Partial<DOMRect>) {
  const el = document.createElement('div')
  el.setAttribute(PANE_DROP_ATTR, paneId)
  stubRect(el, rect)
  document.body.appendChild(el)
  return el
}

function containsPoint(r: DOMRect, x: number, y: number): boolean {
  const inside = x >= r.left && x <= r.right && y >= r.top && y < r.bottom
  return r.width > 0 && inside
}

function elementsAt(x: number, y: number): Element[] {
  const selector = `[${Object.values(ROW_KIND_ATTR).join('],[')}],[${PANE_DROP_ATTR}]`
  return [...document.querySelectorAll<HTMLElement>(selector)]
    .filter((el) => containsPoint(el.getBoundingClientRect(), x, y))
    .reverse()
}

function stubHitTest() {
  document.elementsFromPoint = elementsAt as typeof document.elementsFromPoint
}

function registeredSubjects(rowId: string): SidebarRow[] {
  const row = rowRegistry.get(rowId)
  return row ? [row] : []
}

export const baseRow: SidebarRow = {
  id: 'a',
  kind: 'chat',
  parentId: null,
  order: 0,
  label: 'a',
  workspaceId: 'a',
  working: false,
  hasView: false,
}

type DropMock = Mock<(subjects: SidebarRow[], target: SidebarRow, mode: DropMode) => void>
type PaneDropMock = Mock<(subjects: SidebarRow[], paneId: string, zone: SidebarPaneZone) => void>

export function renderDrag(
  overrides: {
    subjectsFor?: (rowId: string) => SidebarRow[]
    onDrop?: DropMock
    onPaneDrop?: PaneDropMock
    scroller?: HTMLElement | null
  } = {},
) {
  const onDrop: DropMock = overrides.onDrop ?? vi.fn()
  const onPaneDrop: PaneDropMock = overrides.onPaneDrop ?? vi.fn()
  const scrollRef = createRef<HTMLElement>() as { current: HTMLElement | null }
  scrollRef.current = overrides.scroller ?? null
  const view = renderHook(() =>
    useSidebarDrag({
      scrollRef,
      subjectsFor: overrides.subjectsFor ?? registeredSubjects,
      onDrop,
      onPaneDrop,
    }),
  )
  return { ...view, onDrop, onPaneDrop }
}

export const PRESS_AT = 10

function pressEvent(target: HTMLElement): React.PointerEvent {
  return {
    button: 0,
    clientX: PRESS_AT,
    clientY: PRESS_AT,
    pointerId: 1,
    currentTarget: target,
  } as unknown as React.PointerEvent
}

export function press(
  hook: { current: ReturnType<typeof useSidebarDrag> },
  row: SidebarRow,
  target: HTMLElement,
) {
  act(() => hook.current.onPointerDownDrag(row, pressEvent(target)))
}

export function move(x: number, y: number, buttons = 1) {
  act(() => {
    window.dispatchEvent(
      new MouseEvent('pointermove', { clientX: x, clientY: y, bubbles: true, buttons }),
    )
  })
}

export function release(x: number, y: number) {
  act(() => {
    window.dispatchEvent(new MouseEvent('pointerup', { clientX: x, clientY: y, bubbles: true }))
  })
}

export function setUpDragHarness(): void {
  beforeEach(() => {
    rowRegistry.clear()
    Element.prototype.setPointerCapture = () => {}
    vi.stubGlobal('requestAnimationFrame', () => 0)
    vi.stubGlobal('cancelAnimationFrame', () => {})
    stubHitTest()
    seedRepos([
      {
        id: 'repo-1',
        projectId: 'proj-1',
        name: 'repo-1',
        avatarLabel: 'R',
        avatarColor: 'bg-indigo-700',
        defaultWorkspaceId: 'home-1',
        workspaces: [
          { id: 'a', branch: 'a', age: '' },
          { id: 'b', branch: 'b', age: '' },
          { id: 'grandchild', branch: 'grandchild', age: '' },
          { id: 'ab', branch: 'ab', age: '' },
        ],
      },
    ])
  })

  afterEach(() => {
    cleanup()
    document.body.innerHTML = ''
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })
}
