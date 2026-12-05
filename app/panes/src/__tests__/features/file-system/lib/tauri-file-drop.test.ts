import type { RefObject } from 'react'
import { describe, expect, it, beforeEach, afterEach, vi } from 'vitest'
import { act, fireEvent, renderHook, waitFor } from '@testing-library/react'
import { deliverShellFileDrop, useTauriFileDrop } from '@/features/file-system/lib/tauri-file-drop'

function rect(left: number, top: number, right: number, bottom: number): DOMRect {
  return {
    left,
    top,
    right,
    bottom,
    width: right - left,
    height: bottom - top,
    x: left,
    y: top,
    toJSON: () => ({}),
  }
}

type DragDropCallback = (event: { payload: Record<string, unknown> }) => void

const { onDragDropEvent, stop, isTauriMock } = vi.hoisted(() => ({
  onDragDropEvent: vi.fn(),
  stop: vi.fn(),
  isTauriMock: vi.fn(() => true),
}))

vi.mock('@tauri-apps/api/webview', () => ({
  getCurrentWebview: () => ({ onDragDropEvent }),
}))

vi.mock('@/lib/crowbar-bridge', () => ({ isTauri: isTauriMock }))

function containerRefWithRect(r: DOMRect): RefObject<HTMLElement | null> {
  const el = document.createElement('div')
  el.getBoundingClientRect = () => r
  return { current: el }
}

describe('useTauriFileDrop', () => {
  beforeEach(() => {
    onDragDropEvent.mockReset()
    stop.mockReset()
    isTauriMock.mockReset()
    isTauriMock.mockReturnValue(true)
  })

  it('calls onDrop with the paths for a drop inside the container rect', async () => {
    let capturedCallback: DragDropCallback | undefined
    onDragDropEvent.mockImplementation(async (cb: DragDropCallback) => {
      capturedCallback = cb
      return stop
    })
    const containerRef = containerRefWithRect(rect(0, 0, 100, 100))
    const onDrop = vi.fn()

    renderHook(() => useTauriFileDrop(containerRef, onDrop))

    await waitFor(() => expect(capturedCallback).toBeDefined())
    capturedCallback!({
      payload: { type: 'drop', position: { x: 50, y: 50 }, paths: ['/a/b.png'] },
    })

    expect(onDrop).toHaveBeenCalledWith(['/a/b.png'])
  })

  it('counts a drop on the container edge as inside it', async () => {
    let capturedCallback: DragDropCallback | undefined
    onDragDropEvent.mockImplementation(async (cb: DragDropCallback) => {
      capturedCallback = cb
      return stop
    })
    const onDrop = vi.fn()

    renderHook(() => useTauriFileDrop(containerRefWithRect(rect(0, 0, 100, 100)), onDrop))

    await waitFor(() => expect(capturedCallback).toBeDefined())
    capturedCallback!({ payload: { type: 'drop', position: { x: 100, y: 0 }, paths: ['/edge'] } })

    expect(onDrop).toHaveBeenCalledWith(['/edge'])
  })

  it('does not call onDrop for a drop outside the container rect', async () => {
    let capturedCallback: DragDropCallback | undefined
    onDragDropEvent.mockImplementation(async (cb: DragDropCallback) => {
      capturedCallback = cb
      return stop
    })
    const containerRef = containerRefWithRect(rect(0, 0, 100, 100))
    const onDrop = vi.fn()

    renderHook(() => useTauriFileDrop(containerRef, onDrop))

    await waitFor(() => expect(capturedCallback).toBeDefined())
    capturedCallback!({
      payload: { type: 'drop', position: { x: 500, y: 500 }, paths: ['/a/b.png'] },
    })

    expect(onDrop).not.toHaveBeenCalled()
  })

  it('ignores a non-drop payload type (e.g. over/cancel)', async () => {
    let capturedCallback: DragDropCallback | undefined
    onDragDropEvent.mockImplementation(async (cb: DragDropCallback) => {
      capturedCallback = cb
      return stop
    })
    const containerRef = containerRefWithRect(rect(0, 0, 100, 100))
    const onDrop = vi.fn()

    renderHook(() => useTauriFileDrop(containerRef, onDrop))

    await waitFor(() => expect(capturedCallback).toBeDefined())
    capturedCallback!({ payload: { type: 'over', position: { x: 50, y: 50 } } })
    capturedCallback!({ payload: { type: 'cancel' } })

    expect(onDrop).not.toHaveBeenCalled()
  })

  it('does not call onDrop when the container ref has gone null', async () => {
    let capturedCallback: DragDropCallback | undefined
    onDragDropEvent.mockImplementation(async (cb: DragDropCallback) => {
      capturedCallback = cb
      return stop
    })
    const containerRef: RefObject<HTMLElement | null> = { current: null }
    const onDrop = vi.fn()

    renderHook(() => useTauriFileDrop(containerRef, onDrop))

    await waitFor(() => expect(capturedCallback).toBeDefined())
    capturedCallback!({
      payload: { type: 'drop', position: { x: 50, y: 50 }, paths: ['/a/b.png'] },
    })

    expect(onDrop).not.toHaveBeenCalled()
  })

  it('never subscribes when not running under Tauri', async () => {
    isTauriMock.mockReturnValue(false)
    const containerRef = containerRefWithRect(rect(0, 0, 100, 100))

    renderHook(() => useTauriFileDrop(containerRef, vi.fn()))

    await Promise.resolve()
    expect(onDragDropEvent).not.toHaveBeenCalled()
  })

  it('calls the returned stop() on unmount even when it races the async subscribe', async () => {
    let resolveSubscribe: ((stopFn: () => void) => void) | undefined
    onDragDropEvent.mockImplementation(
      () =>
        new Promise<() => void>((resolve) => {
          resolveSubscribe = resolve
        }),
    )
    const containerRef = containerRefWithRect(rect(0, 0, 100, 100))

    const { unmount } = renderHook(() => useTauriFileDrop(containerRef, vi.fn()))

    await waitFor(() => expect(onDragDropEvent).toHaveBeenCalled())
    unmount()
    expect(stop).not.toHaveBeenCalled()

    resolveSubscribe!(stop)
    await waitFor(() => expect(stop).toHaveBeenCalledTimes(1))
  })
})

describe('useTauriFileDrop — cross-consumer arbitration', () => {
  const originalElementFromPoint = document.elementFromPoint

  beforeEach(() => {
    onDragDropEvent.mockReset()
    stop.mockReset()
    isTauriMock.mockReset()
    isTauriMock.mockReturnValue(true)
    // @ts-expect-error -- deleting a possibly-absent jsdom API for a clean slate
    delete document.elementFromPoint
  })

  afterEach(() => {
    if (originalElementFromPoint) document.elementFromPoint = originalElementFromPoint
    // @ts-expect-error -- see beforeEach: only restore if jsdom ever had one
    else delete document.elementFromPoint
  })

  function mockElement(r: DOMRect): HTMLElement {
    const el = document.createElement('div')
    el.getBoundingClientRect = () => r
    return el
  }

  async function mountTwo(
    outerOnDrop: (paths: string[]) => void,
    innerOnDrop: (paths: string[]) => void,
    outerEl: HTMLElement,
    innerEl: HTMLElement,
  ): Promise<DragDropCallback[]> {
    const callbacks: DragDropCallback[] = []
    onDragDropEvent.mockImplementation(async (cb: DragDropCallback) => {
      callbacks.push(cb)
      return stop
    })
    renderHook(() => useTauriFileDrop({ current: outerEl }, outerOnDrop))
    renderHook(() => useTauriFileDrop({ current: innerEl }, innerOnDrop))
    await waitFor(() => expect(callbacks.length).toBe(1))
    return callbacks
  }

  it('a drop on the composer pill (nested in the pane) only reaches the composer, not the pane', async () => {
    const paneEl = mockElement(rect(0, 0, 400, 400))
    const pillEl = mockElement(rect(20, 320, 380, 360))
    paneEl.appendChild(pillEl)

    const paneDrop = vi.fn()
    const pillDrop = vi.fn()
    const callbacks = await mountTwo(paneDrop, pillDrop, paneEl, pillEl)

    for (const cb of callbacks) {
      cb({ payload: { type: 'drop', position: { x: 100, y: 340 }, paths: ['/a/file.pdf'] } })
    }

    expect(pillDrop).toHaveBeenCalledWith(['/a/file.pdf'])
    expect(paneDrop).not.toHaveBeenCalled()
  })

  it('picks the nested consumer whichever registers first', async () => {
    const paneEl = mockElement(rect(0, 0, 400, 400))
    const pillEl = mockElement(rect(20, 320, 380, 360))
    paneEl.appendChild(pillEl)

    const paneDrop = vi.fn()
    const pillDrop = vi.fn()
    const callbacks = await mountTwo(pillDrop, paneDrop, pillEl, paneEl)

    for (const cb of callbacks) {
      cb({ payload: { type: 'drop', position: { x: 100, y: 340 }, paths: ['/a/file.pdf'] } })
    }

    expect(pillDrop).toHaveBeenCalledWith(['/a/file.pdf'])
    expect(paneDrop).not.toHaveBeenCalled()
  })

  it('hands a drop on one container registered twice to exactly one handler', async () => {
    const el = mockElement(rect(0, 0, 400, 400))
    const first = vi.fn()
    const second = vi.fn()
    const callbacks = await mountTwo(first, second, el, el)

    for (const cb of callbacks) {
      cb({ payload: { type: 'drop', position: { x: 10, y: 10 }, paths: ['/a/file.pdf'] } })
    }

    expect(first.mock.calls.length + second.mock.calls.length).toBe(1)
  })

  it('still opens on the pane when the drop lands outside the nested composer pill', async () => {
    const paneEl = mockElement(rect(0, 0, 400, 400))
    const pillEl = mockElement(rect(20, 320, 380, 360))
    paneEl.appendChild(pillEl)

    const paneDrop = vi.fn()
    const pillDrop = vi.fn()
    const callbacks = await mountTwo(paneDrop, pillDrop, paneEl, pillEl)

    for (const cb of callbacks) {
      cb({ payload: { type: 'drop', position: { x: 100, y: 50 }, paths: ['/a/file.pdf'] } })
    }

    expect(paneDrop).toHaveBeenCalledWith(['/a/file.pdf'])
    expect(pillDrop).not.toHaveBeenCalled()
  })

  it('dispatches to the smaller of two unrelated (non-nested) overlapping consumers, e.g. a portal-rendered modal over the pane', async () => {
    const paneEl = mockElement(rect(0, 0, 400, 400))
    const modalEl = mockElement(rect(150, 150, 250, 250))

    const paneDrop = vi.fn()
    const modalDrop = vi.fn()
    const callbacks = await mountTwo(paneDrop, modalDrop, paneEl, modalEl)

    for (const cb of callbacks) {
      cb({ payload: { type: 'drop', position: { x: 200, y: 200 }, paths: ['/b/img.png'] } })
    }

    expect(modalDrop).toHaveBeenCalledWith(['/b/img.png'])
    expect(paneDrop).not.toHaveBeenCalled()
  })

  it('keeps the smaller unrelated consumer when the larger registers after it', async () => {
    const modalEl = mockElement(rect(150, 150, 250, 250))
    const paneEl = mockElement(rect(0, 0, 400, 400))

    const modalDrop = vi.fn()
    const paneDrop = vi.fn()
    const callbacks = await mountTwo(modalDrop, paneDrop, modalEl, paneEl)

    for (const cb of callbacks) {
      cb({ payload: { type: 'drop', position: { x: 200, y: 200 }, paths: ['/b/img.png'] } })
    }

    expect(modalDrop).toHaveBeenCalledWith(['/b/img.png'])
    expect(paneDrop).not.toHaveBeenCalled()
  })

  it('prefers document.elementFromPoint over rect geometry when it is available', async () => {
    const sameRect = rect(0, 0, 300, 300)
    const hiddenEl = mockElement(sameRect)
    const visibleEl = mockElement(sameRect)

    document.elementFromPoint = vi.fn(() => visibleEl)

    const hiddenDrop = vi.fn()
    const visibleDrop = vi.fn()
    const callbacks = await mountTwo(hiddenDrop, visibleDrop, hiddenEl, visibleEl)

    for (const cb of callbacks) {
      cb({ payload: { type: 'drop', position: { x: 150, y: 150 }, paths: ['/c/note.txt'] } })
    }

    expect(visibleDrop).toHaveBeenCalledWith(['/c/note.txt'])
    expect(hiddenDrop).not.toHaveBeenCalled()
  })

  it('dispatches to nobody when elementFromPoint resolves outside every registered consumer', async () => {
    const paneEl = mockElement(rect(0, 0, 400, 400))
    const otherEl = mockElement(rect(0, 0, 400, 400))
    const unrelatedEl = document.createElement('div')

    document.elementFromPoint = vi.fn(() => unrelatedEl)

    const paneDrop = vi.fn()
    const otherDrop = vi.fn()
    const callbacks = await mountTwo(paneDrop, otherDrop, paneEl, otherEl)

    for (const cb of callbacks) {
      cb({ payload: { type: 'drop', position: { x: 150, y: 150 }, paths: ['/d/z.txt'] } })
    }

    expect(paneDrop).not.toHaveBeenCalled()
    expect(otherDrop).not.toHaveBeenCalled()
  })

  it('dispatches to nobody when elementFromPoint itself returns null (a point outside any rendered element)', async () => {
    const paneEl = mockElement(rect(0, 0, 400, 400))
    const otherEl = mockElement(rect(0, 0, 400, 400))

    document.elementFromPoint = vi.fn(() => null)

    const paneDrop = vi.fn()
    const otherDrop = vi.fn()
    const callbacks = await mountTwo(paneDrop, otherDrop, paneEl, otherEl)

    for (const cb of callbacks) {
      cb({ payload: { type: 'drop', position: { x: 150, y: 150 }, paths: ['/e/z.txt'] } })
    }

    expect(paneDrop).not.toHaveBeenCalled()
    expect(otherDrop).not.toHaveBeenCalled()
  })
})

describe('deliverShellFileDrop', () => {
  interface ShellWindow {
    crowbar?: { post: (text: string) => void; onmessage: null }
  }

  beforeEach(() => {
    onDragDropEvent.mockReset()
    isTauriMock.mockReset()
    isTauriMock.mockReturnValue(false)
    ;(window as ShellWindow).crowbar = { post: () => {}, onmessage: null }
  })

  afterEach(() => {
    delete (window as ShellWindow).crowbar
  })

  it('hands a drop the shell gave the page to the consumer under it, without Tauri', () => {
    const onDrop = vi.fn()
    renderHook(() => useTauriFileDrop(containerRefWithRect(rect(0, 0, 100, 100)), onDrop))
    const taken = [
      deliverShellFileDrop({ x: 50, y: 50 }, ['/a/b.png']),
      deliverShellFileDrop({ x: 500, y: 500 }, ['/far']),
    ]
    expect([taken, onDrop.mock.calls, onDragDropEvent.mock.calls]).toEqual([
      [true, false],
      [[['/a/b.png']]],
      [],
    ])
  })
})

describe('useTauriFileDrop — the drag in flight', () => {
  interface ShellWindow {
    crowbar?: { post: (text: string) => void; onmessage: null }
  }

  beforeEach(() => {
    onDragDropEvent.mockReset()
    isTauriMock.mockReset()
    isTauriMock.mockReturnValue(false)
    ;(window as ShellWindow).crowbar = { post: () => {}, onmessage: null }
  })

  afterEach(() => {
    delete (window as ShellWindow).crowbar
    document.body.replaceChildren()
  })

  const FILES = { dataTransfer: { types: ['Files'] } }

  function mounted(parent: HTMLElement = document.body) {
    const el = document.createElement('div')
    parent.appendChild(el)
    const onDrop = vi.fn()
    const hook = renderHook(() => useTauriFileDrop({ current: el }, onDrop))
    return { el, onDrop, hook }
  }

  it('marks only the innermost consumer under a dragged file as the drop target', () => {
    const surface = mounted()
    const pill = mounted(surface.el)
    const inPill = document.createElement('span')
    pill.el.appendChild(inPill)

    fireEvent.dragOver(inPill, FILES)

    expect([surface.hook.result.current, pill.hook.result.current]).toEqual([false, true])
  })

  it('moves the drop target to the surface when the file leaves the inner consumer', () => {
    const surface = mounted()
    const pill = mounted(surface.el)
    const beside = document.createElement('span')
    surface.el.appendChild(beside)

    fireEvent.dragOver(pill.el, FILES)
    fireEvent.dragOver(beside, FILES)

    expect([surface.hook.result.current, pill.hook.result.current]).toEqual([true, false])
  })

  it('ignores a drag that carries no files', () => {
    const surface = mounted()

    fireEvent.dragOver(surface.el, { dataTransfer: { types: ['text/plain'] } })

    expect(surface.hook.result.current).toBe(false)
  })

  it('clears the drop target when the drag leaves the page, ends or is dropped in the page', () => {
    const surface = mounted()
    const clearings = [
      () => fireEvent.dragLeave(surface.el, { relatedTarget: null }),
      () => fireEvent.dragEnd(surface.el),
      () => fireEvent.drop(surface.el, FILES),
    ]
    const after = clearings.map((clear) => {
      fireEvent.dragOver(surface.el, FILES)
      const during = surface.hook.result.current
      clear()
      return [during, surface.hook.result.current]
    })

    expect(after).toEqual([
      [true, false],
      [true, false],
      [true, false],
    ])
  })

  it('keeps the drop target while the drag moves between elements inside it', () => {
    const surface = mounted()
    const inner = document.createElement('span')
    surface.el.appendChild(inner)

    fireEvent.dragOver(surface.el, FILES)
    fireEvent(surface.el, new MouseEvent('dragleave', { bubbles: true, relatedTarget: inner }))

    expect(surface.hook.result.current).toBe(true)
  })

  it('clears the drop target when the shell takes the drop, whoever receives it', () => {
    const surface = mounted()
    const other = mounted()
    fireEvent.dragOver(surface.el, FILES)

    act(() => {
      deliverShellFileDrop({ x: 900, y: 900 }, ['/a.png'])
    })

    expect([surface.hook.result.current, other.hook.result.current]).toEqual([false, false])
  })

  it('hands the drop to the consumer the drag was over, wherever the shell says it landed', () => {
    const surface = mounted()
    const pill = mounted(surface.el)
    fireEvent.dragOver(surface.el, FILES)

    const taken = deliverShellFileDrop({ x: 900, y: 900 }, ['/a.png'])

    expect([taken, surface.onDrop.mock.calls, pill.onDrop.mock.calls]).toEqual([
      true,
      [[['/a.png']]],
      [],
    ])
  })

  it('does not hand a second drop to a drag that already ended', () => {
    const surface = mounted()
    fireEvent.dragOver(surface.el, FILES)
    fireEvent.dragEnd(surface.el)

    const taken = deliverShellFileDrop({ x: 900, y: 900 }, ['/a.png'])

    expect([taken, surface.onDrop.mock.calls]).toEqual([false, []])
  })

  it('forgets the drop target of a consumer that unmounts mid-drag', () => {
    const surface = mounted()
    const other = mounted()
    fireEvent.dragOver(surface.el, FILES)

    surface.hook.unmount()

    expect([other.hook.result.current, deliverShellFileDrop({ x: 900, y: 900 }, ['/a'])]).toEqual([
      false,
      false,
    ])
  })
})
