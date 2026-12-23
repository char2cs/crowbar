import { act } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { toast } from '@/features/window/stores/notice/toast-store'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import {
  PRESS_AT,
  ROW_H,
  SIDEBAR_DRAG_THRESHOLD_PX,
  baseRow,
  makePane,
  makeRow,
  move,
  paneBox,
  press,
  release,
  renderDrag,
  rowRegistry,
  rowRect,
  stubRect,
  setUpDragHarness,
} from '@/__tests__/components/sidebar/test-support/drag-harness'

vi.mock('@/features/window/stores/notice/toast-store', () => ({
  toast: { error: vi.fn(), info: vi.fn(), success: vi.fn() },
}))

setUpDragHarness()

beforeEach(() => {
  vi.mocked(toast.error).mockClear()
})

describe('useSidebarDrag', () => {
  it.each([
    ['under the threshold', SIDEBAR_DRAG_THRESHOLD_PX - 1],
    ['EXACTLY the threshold — it is a strict "greater than"', SIDEBAR_DRAG_THRESHOLD_PX],
  ])('a press %s does not start a drag', (_name, distance) => {
    const rowA = makeRow(baseRow, 0)
    const { result, onDrop } = renderDrag()

    press(result, baseRow, rowA)
    move(PRESS_AT + distance, PRESS_AT)

    expect(result.current.dragging).toBe(false)
    expect(onDrop).not.toHaveBeenCalled()
  })

  it('a drag still starts even if setPointerCapture throws', () => {
    const rowA = makeRow(baseRow, 0)
    Element.prototype.setPointerCapture = () => {
      throw new DOMException('no such pointer', 'NotFoundError')
    }
    const { result } = renderDrag()

    press(result, baseRow, rowA)
    move(10 + SIDEBAR_DRAG_THRESHOLD_PX + 1, 10)

    expect(result.current.dragging).toBe(true)
    release(10 + SIDEBAR_DRAG_THRESHOLD_PX + 1, 10)
  })

  it('stops listening to the window once unmounted', () => {
    const removed = vi.spyOn(window, 'removeEventListener')
    const { unmount } = renderDrag()
    unmount()
    expect(removed.mock.calls.map(([type]) => type)).toEqual(
      expect.arrayContaining(['pointermove', 'pointerup', 'pointercancel', 'blur']),
    )
    removed.mockRestore()
  })

  it('a press past the threshold starts a drag', () => {
    const rowA = makeRow(baseRow, 0)
    const { result } = renderDrag()

    press(result, baseRow, rowA)
    move(10 + SIDEBAR_DRAG_THRESHOLD_PX + 1, 10)

    expect(result.current.dragging).toBe(true)
    expect(result.current.draggingIds.includes('a')).toBe(true)
    release(10, 10)
  })

  it('drops onto a row: onDrop fires with the subjects, the REAL target row, and the resolved mode', () => {
    const target: SidebarRow = {
      id: 'b',
      kind: 'chat',
      parentId: null,
      order: 7,
      label: 'b the real row',
      workspaceId: 'ws-b',
      working: false,
      hasView: true,
    }
    const rowA = makeRow(baseRow, 0)
    makeRow(target, 1)
    const { result, onDrop } = renderDrag()

    press(result, baseRow, rowA)
    move(10, ROW_H + 2)
    release(10, ROW_H + 2)

    expect(onDrop).toHaveBeenCalledTimes(1)
    const [subjects, hitTarget, mode] = onDrop.mock.calls[0]
    expect(subjects).toEqual([baseRow])
    expect(hitTarget).toEqual(target)
    expect(mode).toBe('before')
    expect(result.current.dragging).toBe(false)
  })

  it('drops a chat dead-centre on a folder row: the resolved mode is "into", not a reorder', () => {
    const chatSubject: SidebarRow = {
      id: 'chat-a',
      kind: 'chat',
      parentId: null,
      order: 0,
      label: 'chat a',
      workspaceId: 'ws-1',
      working: false,
      hasView: false,
    }
    const folderTarget: SidebarRow = {
      id: 'folder-1',
      kind: 'folder',
      parentId: null,
      order: 1,
      label: 'Notes',
      workspaceId: null,
      working: false,
      hasView: false,
    }
    const rowA = makeRow(chatSubject, 0)
    makeRow(folderTarget, 1)
    const { result, onDrop } = renderDrag()

    press(result, chatSubject, rowA)
    move(10, ROW_H + ROW_H / 2)
    release(10, ROW_H + ROW_H / 2)

    expect(onDrop).toHaveBeenCalledTimes(1)
    const [subjects, hitTarget, mode] = onDrop.mock.calls[0]
    expect(subjects).toEqual([chatSubject])
    expect(hitTarget).toEqual(folderTarget)
    expect(mode).toBe('into')
  })

  it('refuses the drop rather than hand the caller a target it can no longer resolve', () => {
    const rowA = makeRow(baseRow, 0)
    makeRow({ ...baseRow, id: 'b', label: 'b' }, 1)
    rowRegistry.delete('b')
    const { result, onDrop } = renderDrag()

    press(result, baseRow, rowA)
    move(10, ROW_H + 2)
    release(10, ROW_H + 2)

    expect(onDrop).not.toHaveBeenCalled()
  })

  it('dropping on the middle third of a pane calls onPaneDrop with zone center', () => {
    const rowA = makeRow(baseRow, 0)
    makePane('pane-1', paneBox(300))
    const { result, onPaneDrop } = renderDrag()

    press(result, baseRow, rowA)
    move(400, 200)
    release(400, 200)

    expect(onPaneDrop).toHaveBeenCalledWith([baseRow], 'pane-1', 'center')
  })

  it('dropping on the edge of a pane calls onPaneDrop with a side zone', () => {
    const rowA = makeRow(baseRow, 0)
    makePane('pane-1', paneBox(300))
    const { result, onPaneDrop } = renderDrag()

    press(result, baseRow, rowA)
    move(310, 200)
    release(310, 200)

    expect(onPaneDrop).toHaveBeenCalledWith([baseRow], 'pane-1', 'left')
  })

  it('refuses a drop onto the dragged row’s own descendant, via its published path', () => {
    const rowA = makeRow(baseRow, 0)
    makeRow({ ...baseRow, id: 'grandchild', label: 'grandchild' }, 1, { path: '/root/a/' })
    const { result, onDrop } = renderDrag()

    press(result, baseRow, rowA)
    move(10, ROW_H + 2)
    release(10, ROW_H + 2)

    expect(onDrop).not.toHaveBeenCalled()
  })

  it('surfaces a toast when the hit test refuses the ONLY row under the release point, not silence', () => {
    const rowA = makeRow(baseRow, 0)
    makeRow({ ...baseRow, id: 'grandchild', label: 'grandchild' }, 1, { path: '/root/a/' })
    const { result, onDrop } = renderDrag()

    press(result, baseRow, rowA)
    move(10, ROW_H + 2)
    release(10, ROW_H + 2)

    expect(onDrop).not.toHaveBeenCalled()
    expect(toast.error).toHaveBeenCalledWith("Can't move a there")
  })

  it('does not toast when the release lands back on the dragged row itself', () => {
    const rowA = makeRow(baseRow, 0)
    const { result, onDrop } = renderDrag()

    press(result, baseRow, rowA)
    move(10, ROW_H + 2)
    move(10, 3)
    release(10, 3)

    expect(onDrop).not.toHaveBeenCalled()
    expect(toast.error).not.toHaveBeenCalled()
  })

  it('does not refuse on a false substring match — a sibling path is not an ancestry hit', () => {
    const rowA = makeRow(baseRow, 0)
    makeRow({ ...baseRow, id: 'ab', label: 'ab' }, 1, { path: '/ab/' })
    const { result, onDrop } = renderDrag()

    press(result, baseRow, rowA)
    move(10, ROW_H + 2)
    release(10, ROW_H + 2)

    expect(onDrop).toHaveBeenCalledTimes(1)
  })

  it('a working row arms a drag like any other — pickup is no longer refused', () => {
    const workingRow: SidebarRow = { ...baseRow, working: true }
    const rowA = makeRow(workingRow, 0)
    const { result } = renderDrag({ subjectsFor: () => [workingRow] })

    press(result, workingRow, rowA)
    move(10, ROW_H + 2)

    expect(result.current.dragging).toBe(true)
    expect(result.current.ghostRows).not.toBeNull()
    release(10, ROW_H + 2)
  })

  it('a working chat dropped onto a pane still opens a split', () => {
    const workingRow: SidebarRow = { ...baseRow, working: true }
    const rowA = makeRow(workingRow, 0)
    makePane('pane-1', paneBox(300))
    const { result, onPaneDrop } = renderDrag({ subjectsFor: () => [workingRow] })

    press(result, workingRow, rowA)
    move(400, 200)
    release(400, 200)

    expect(onPaneDrop).toHaveBeenCalledWith([workingRow], 'pane-1', 'center')
  })

  it('a working chat dropped onto another row is still refused, with the same toast as any other refused reorder', () => {
    const workingRow: SidebarRow = { ...baseRow, working: true }
    const rowA = makeRow(workingRow, 0)
    makeRow({ ...baseRow, id: 'b', label: 'b' }, 1)
    const { result, onDrop } = renderDrag({ subjectsFor: () => [workingRow] })

    press(result, workingRow, rowA)
    move(10, ROW_H + 2)
    release(10, ROW_H + 2)

    expect(onDrop).not.toHaveBeenCalled()
    expect(toast.error).toHaveBeenCalledWith("Can't move a there")
  })

  it('clears dragging state and the ghost after a release', () => {
    const rowA = makeRow(baseRow, 0)
    const target: SidebarRow = { ...baseRow, id: 'b', label: 'b' }
    makeRow(target, 1)
    const { result } = renderDrag()

    press(result, baseRow, rowA)
    move(10, ROW_H + 2)
    expect(result.current.dragging).toBe(true)
    expect(result.current.ghostRows).not.toBeNull()

    release(10, ROW_H + 2)
    expect(result.current.dragging).toBe(false)
    expect(result.current.ghostRows).toBeNull()
    expect(result.current.draggingIds.length).toBe(0)
    expect(result.current.nestTargetId).toBeNull()
    expect(result.current.paneHit).toBeNull()
  })

  it('clones the ACTUAL pressed element, not the first DOM node sharing its id', () => {
    const treeCopy = makeRow(baseRow, 0)
    treeCopy.setAttribute('data-test-marker', 'tree')
    const recentsCopy = makeRow(baseRow, 5)
    recentsCopy.setAttribute('data-test-marker', 'recents')
    const { result } = renderDrag()

    press(result, baseRow, recentsCopy)
    move(10, 5 * ROW_H + SIDEBAR_DRAG_THRESHOLD_PX + 1)

    expect(result.current.ghostRows).not.toBeNull()
    const clonedNode = result.current.ghostRows!.nodes[0]
    expect(clonedNode.getAttribute('data-test-marker')).toBe('recents')
    release(10, 5 * ROW_H + SIDEBAR_DRAG_THRESHOLD_PX + 1)
  })

  it('a pointercancel ends the drag without committing anything', () => {
    const rowA = makeRow(baseRow, 0)
    makeRow({ ...baseRow, id: 'b', label: 'b' }, 1)
    const { result, onDrop, onPaneDrop } = renderDrag()

    press(result, baseRow, rowA)
    move(10, ROW_H + 2)
    act(() => {
      window.dispatchEvent(new Event('pointercancel', { bubbles: true }))
    })

    expect(result.current.dragging).toBe(false)
    expect(onDrop).not.toHaveBeenCalled()
    expect(onPaneDrop).not.toHaveBeenCalled()
  })

  it('dragProps publishes the row’s kind attribute and container', () => {
    const { result } = renderDrag()
    const props = result.current.dragProps(baseRow, {
      path: '/a/',
      expanded: true,
      hasChildren: false,
    })
    expect(props['data-sidebar-chat-drop']).toBe('a')
    expect(props['data-sidebar-drop-parent']).toBe('')
    expect(props['data-sidebar-path']).toBe('/a/')
    expect(props['data-sidebar-expanded']).toBe('')
    expect(props['data-sidebar-children']).toBeUndefined()
  })

  it('a stray element carrying the old trash-drop attribute is not treated as a drop target', () => {
    const rowA = makeRow(baseRow, 0)
    const stray = document.createElement('div')
    stray.setAttribute('data-sidebar-trash-drop', '')
    stubRect(stray, { top: 500, bottom: 600, left: 0, right: 300, width: 300, height: 100 })
    document.body.appendChild(stray)
    const { result, onDrop, onPaneDrop } = renderDrag()

    press(result, baseRow, rowA)
    move(10, 550)
    release(10, 550)

    expect(onDrop).not.toHaveBeenCalled()
    expect(onPaneDrop).not.toHaveBeenCalled()
  })

  it('carries every row the selection names, and hands them all to onDrop', () => {
    const rowA = makeRow(baseRow, 0)
    makeRow({ ...baseRow, id: 'b', label: 'b' }, 1)
    const second: SidebarRow = { ...baseRow, id: 'ab', label: 'ab', order: 2 }
    makeRow(second, 2)
    const { result, onDrop } = renderDrag({
      subjectsFor: (id) => (id === 'a' ? [baseRow, second] : [rowRegistry.get(id)!]),
    })

    press(result, baseRow, rowA)
    move(10, ROW_H + 2)
    expect([...result.current.draggingIds]).toEqual(['a', 'ab'])
    expect(result.current.ghostRows?.count).toBe(2)
    release(10, ROW_H + 2)

    expect(onDrop.mock.calls[0][0].map((r) => r.id)).toEqual(['a', 'ab'])
  })

  it('a pointer held at the list edge scrolls it and drops on the row that slid under it', () => {
    const frames: FrameRequestCallback[] = []
    vi.stubGlobal('requestAnimationFrame', (cb: FrameRequestCallback) => frames.push(cb))
    const scroller = document.createElement('div')
    let scrollTop = 0
    Object.defineProperty(scroller, 'scrollTop', {
      get: () => scrollTop,
      set: (v: number) => void (scrollTop = Math.max(0, Math.min(v, ROW_H))),
    })
    stubRect(scroller, { top: 0, bottom: 3 * ROW_H, height: 3 * ROW_H, right: 200, width: 200 })
    document.body.appendChild(scroller)
    const ids = ['a', 'b', 'ab', 'grandchild']
    const els = ids.map((id, i) => makeRow({ ...baseRow, id, label: id, order: i }, i))
    els.forEach((el, i) => {
      el.getBoundingClientRect = () => rowRect(i, scrollTop)
    })
    const { result, onDrop } = renderDrag({ scroller })

    press(result, baseRow, els[0])
    move(10, 3 * ROW_H - 8)
    move(10, 3 * ROW_H - 8)
    for (let i = 0; i < 4; i++) act(() => frames.splice(0).forEach((cb) => cb(0)))
    release(10, 3 * ROW_H - 8)

    expect(scrollTop).toBe(ROW_H)
    expect(onDrop.mock.calls[0][1].id).toBe('grandchild')
  })
})
