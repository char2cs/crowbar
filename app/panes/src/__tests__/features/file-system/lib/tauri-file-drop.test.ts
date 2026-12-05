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

type Drop = (position: { x: number; y: number }, paths: string[]) => void

function captureTauriDrops(): () => Promise<DragDropCallback> {
  let captured: DragDropCallback | undefined
  onDragDropEvent.mockImplementation(async (cb: DragDropCallback) => {
    captured = cb
    return stop
  })
  return async () => {
    await waitFor(() => expect(captured).toBeDefined())
    return captured!
  }
}

function dropVia(callback: DragDropCallback): Drop {
  return (position, paths) => callback({ payload: { type: 'drop', position, paths } })
}

describe('useTauriFileDrop', () => {
  beforeEach(() => {
    onDragDropEvent.mockReset()
    stop.mockReset()
    isTauriMock.mockReset()
    isTauriMock.mockReturnValue(true)
  })

  async function mountOver(containerRef: RefObject<HTMLElement | null>) {
    const subscribed = captureTauriDrops()
    const onDrop = vi.fn()
    renderHook(() => useTauriFileDrop(containerRef, onDrop))
    return { onDrop, callback: await subscribed() }
  }

  it.each([
    ['inside the container rect', { x: 50, y: 50 }, [[['/p']]]],
    ['on the container edge', { x: 100, y: 0 }, [[['/p']]]],
    ['outside the container rect', { x: 500, y: 500 }, []],
  ])('hands a drop %s to onDrop only when it lands on it', async (_name, position, calls) => {
    const { onDrop, callback } = await mountOver(containerRefWithRect(rect(0, 0, 100, 100)))
    dropVia(callback)(position, ['/p'])
    expect(onDrop.mock.calls).toEqual(calls)
  })

  it('ignores a non-drop payload type (e.g. over/cancel)', async () => {
    const { onDrop, callback } = await mountOver(containerRefWithRect(rect(0, 0, 100, 100)))
    callback({ payload: { type: 'over', position: { x: 50, y: 50 } } })
    callback({ payload: { type: 'cancel' } })
    expect(onDrop).not.toHaveBeenCalled()
  })

  it('does not call onDrop when the container ref has gone null', async () => {
    const { onDrop, callback } = await mountOver({ current: null })
    dropVia(callback)({ x: 50, y: 50 }, ['/a/b.png'])
    expect(onDrop).not.toHaveBeenCalled()
  })

  it('never subscribes when not running under Tauri', async () => {
    isTauriMock.mockReturnValue(false)
    renderHook(() => useTauriFileDrop(containerRefWithRect(rect(0, 0, 100, 100)), vi.fn()))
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

  async function mountTwo(first: HTMLElement, second: HTMLElement) {
    const subscribed = captureTauriDrops()
    const handlers = [vi.fn(), vi.fn()] as const
    renderHook(() => useTauriFileDrop({ current: first }, handlers[0]))
    renderHook(() => useTauriFileDrop({ current: second }, handlers[1]))
    return { handlers, drop: dropVia(await subscribed()) }
  }

  function paneWithPill() {
    const pane = mockElement(rect(0, 0, 400, 400))
    const pill = mockElement(rect(20, 320, 380, 360))
    pane.appendChild(pill)
    return { pane, pill }
  }

  it.each([
    ['the pane registers first', false],
    ['the pill registers first', true],
  ])(
    'a drop on the composer pill nested in the pane only reaches the pill when %s',
    async (_n, pillFirst) => {
      const { pane, pill } = paneWithPill()
      const order = pillFirst ? [pill, pane] : [pane, pill]
      const { handlers, drop } = await mountTwo(order[0]!, order[1]!)
      const [pillDrop, paneDrop] = pillFirst ? handlers : [handlers[1], handlers[0]]

      drop({ x: 100, y: 340 }, ['/a/file.pdf'])

      expect([pillDrop.mock.calls, paneDrop.mock.calls]).toEqual([[[['/a/file.pdf']]], []])
    },
  )

  it('hands a drop on one container registered twice to exactly one handler', async () => {
    const el = mockElement(rect(0, 0, 400, 400))
    const { handlers, drop } = await mountTwo(el, el)
    drop({ x: 10, y: 10 }, ['/a/file.pdf'])
    expect(handlers[0].mock.calls.length + handlers[1].mock.calls.length).toBe(1)
  })

  it('still opens on the pane when the drop lands outside the nested composer pill', async () => {
    const { pane, pill } = paneWithPill()
    const { handlers, drop } = await mountTwo(pane, pill)
    drop({ x: 100, y: 50 }, ['/a/file.pdf'])
    expect([handlers[0].mock.calls, handlers[1].mock.calls]).toEqual([[[['/a/file.pdf']]], []])
  })

  it.each([
    ['the larger registers first', false],
    ['the smaller registers first', true],
  ])(
    'dispatches to the smaller of two unrelated overlapping consumers (a portal modal over the pane) when %s',
    async (_n, modalFirst) => {
      const pane = mockElement(rect(0, 0, 400, 400))
      const modal = mockElement(rect(150, 150, 250, 250))
      const { handlers, drop } = await mountTwo(
        ...((modalFirst ? [modal, pane] : [pane, modal]) as [HTMLElement, HTMLElement]),
      )
      const [modalDrop, paneDrop] = modalFirst ? handlers : [handlers[1], handlers[0]]

      drop({ x: 200, y: 200 }, ['/b/img.png'])

      expect([modalDrop.mock.calls, paneDrop.mock.calls]).toEqual([[[['/b/img.png']]], []])
    },
  )

  it('prefers document.elementFromPoint over rect geometry when it is available', async () => {
    const hidden = mockElement(rect(0, 0, 300, 300))
    const visible = mockElement(rect(0, 0, 300, 300))
    document.elementFromPoint = vi.fn(() => visible)
    const { handlers, drop } = await mountTwo(hidden, visible)

    drop({ x: 150, y: 150 }, ['/c/note.txt'])

    expect([handlers[0].mock.calls, handlers[1].mock.calls]).toEqual([[], [[['/c/note.txt']]]])
  })

  it.each([
    ['resolves outside every registered consumer', document.createElement('div')],
    ['itself returns null (a point outside any rendered element)', null],
  ])('dispatches to nobody when elementFromPoint %s', async (_n, atPoint) => {
    document.elementFromPoint = vi.fn(() => atPoint)
    const { handlers, drop } = await mountTwo(
      mockElement(rect(0, 0, 400, 400)),
      mockElement(rect(0, 0, 400, 400)),
    )

    drop({ x: 150, y: 150 }, ['/d/z.txt'])

    expect([handlers[0].mock.calls, handlers[1].mock.calls]).toEqual([[], []])
  })
})

describe('useTauriFileDrop — shell drops and the drag in flight', () => {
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
