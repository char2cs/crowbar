import { createElement, createRef, useRef, type ComponentProps } from 'react'
import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { dockRoomsDuring } from '@/__tests__/__fixtures__/shell/dock-frames'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'
import { observeResizes } from '@/__tests__/__fixtures__/transcript/transcript-layout'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'
import { formatChord } from '@/features/keymaps/lib/chord'
import { tellMessageBoxRoom } from '@/features/agent/chat/dock/message-box-room'
import { AgentEmptyDocument } from '@/features/agent/chat/empty/agent-empty-document'
import type { AgentEmptyDocumentHandle } from '@/features/agent/chat/empty/agent-empty-document-handle'

type Overrides = Partial<Omit<ComponentProps<typeof AgentEmptyDocument>, 'docRef' | 'ref'>>

function DocumentHost(props: Overrides & { handle: React.Ref<AgentEmptyDocumentHandle> }) {
  const docRef = useRef<HTMLDivElement>(null)
  const { handle, ...rest } = props
  return (
    <div className="docwrap">
      <div ref={docRef} className="doc" />
      <AgentEmptyDocument
        ref={handle}
        docRef={docRef}
        hasText={false}
        onSubmit={vi.fn()}
        controls={null}
        attach={null}
        working={false}
        canStop={false}
        sending={false}
        onStop={vi.fn()}
        {...rest}
      />
    </div>
  )
}

function draw(overrides: Overrides = {}) {
  const ref = createRef<AgentEmptyDocumentHandle>()
  const view = render(<DocumentHost handle={ref} {...overrides} />)
  return { ...view, ref }
}

describe('AgentEmptyDocument handle', () => {
  it('tells the phone the room of the bar while an empty thread is shown', () => {
    expect(dockRoomsDuring(() => draw().unmount())).toEqual([100, 0])
    vi.restoreAllMocks()
  })

  it('leaves the last word on its room to the message box that takes its place', () => {
    const takeOver = () => draw().rerender(<div ref={tellMessageBoxRoom} />)
    expect(dockRoomsDuring(takeOver)).toEqual([100, 0, 100])
    vi.restoreAllMocks()
  })

  it('names the chord that sends, since Enter adds a line here', async () => {
    render(<DocumentHost handle={createRef()} hasText />, { wrapper: TooltipProvider })
    await userEvent.hover(screen.getByRole('button', { name: 'Send prompt' }))

    expect(await screen.findByText(`Send — ${formatChord('mod+enter')}`)).toBeInTheDocument()
  })

  it('reports the handle’s own on-screen rect', () => {
    const { ref, container } = draw()

    const handle = container.querySelector('.dochandle') as HTMLElement
    const rect = { top: 84, left: 0, right: 0, bottom: 0, width: 0, height: 0 } as DOMRect
    vi.spyOn(handle, 'getBoundingClientRect').mockReturnValue(rect)

    expect(ref.current?.getHandleRect()).toBe(rect)
  })

  it('reports null once unmounted', () => {
    const { ref, unmount } = draw()
    unmount()

    expect(ref.current).toBeNull()
  })
})

describe('handle placement under the last line', () => {
  function placedWith(bottoms: number[], docTop = 0, overrides: Overrides = {}, text = 'text') {
    const view = draw(overrides)
    const doc = view.container.querySelector('.doc') as HTMLElement
    vi.spyOn(doc, 'getBoundingClientRect').mockReturnValue({ top: docTop } as DOMRect)
    const editable = document.createElement('div')
    editable.setAttribute('data-slate-editor', 'true')
    for (const bottom of bottoms) {
      const p = document.createElement('p')
      p.textContent = text
      vi.spyOn(p, 'getBoundingClientRect').mockReturnValue({ bottom } as DOMRect)
      editable.appendChild(p)
    }
    doc.appendChild(editable)
    view.rerender(<DocumentHost handle={view.ref} {...overrides} />)
    const handle = view.container.querySelector('.dochandle') as HTMLElement
    return { handle }
  }

  const under = (line: number) => `translateY(${line + 4}px)`

  it('sits under a greeting that wraps past the empty first line', () => {
    const view = draw()
    const doc = view.container.querySelector('.doc') as HTMLElement
    vi.spyOn(doc, 'getBoundingClientRect').mockReturnValue({ top: 0 } as DOMRect)
    doc.innerHTML =
      '<div data-slate-editor="true"><p><span data-slate-placeholder="true">A long greeting</span></p></div>'
    const boxed = (selector: string, bottom: number) =>
      vi
        .spyOn(doc.querySelector(selector)!, 'getBoundingClientRect')
        .mockReturnValue({ bottom } as DOMRect)
    boxed('p', 140)
    boxed('[data-slate-placeholder]', 176)
    view.rerender(<DocumentHost handle={view.ref} />)

    const handle = view.container.querySelector('.dochandle') as HTMLElement
    expect(handle.style.transform).toBe(under(176))
  })

  it.each([
    {
      name: 'sits under the LAST paragraph, not the first, when there is more than one',
      bottoms: [100, 250],
      top: 0,
      extra: {},
      text: undefined,
      line: 250,
    },
    {
      name: 'is measured relative to the doc, not the viewport',
      bottoms: [250],
      top: 40,
      extra: {},
      text: undefined,
      line: 210,
    },
    {
      name: 'falls back to the first-line position on a genuinely empty document',
      bottoms: [],
      top: 0,
      extra: {},
      text: undefined,
      line: 88,
    },
    {
      name: 'falls back to the first-line position when the editor holds no text at all',
      bottoms: [100],
      top: 0,
      extra: {},
      text: '',
      line: 88,
    },
    {
      name: 'adds headerClearancePx to the fallback position on a genuinely empty document',
      bottoms: [],
      top: 0,
      extra: { headerClearancePx: 52 },
      text: undefined,
      line: 140,
    },
    {
      name: 'ignores headerClearancePx once there is a real last line to measure',
      bottoms: [100, 250],
      top: 0,
      extra: { headerClearancePx: 52 },
      text: undefined,
      line: 250,
    },
  ])('$name', ({ bottoms, top, extra, text, line }) => {
    expect(placedWith(bottoms, top, extra, text).handle.style.transform).toBe(under(line))
  })
})

describe('AgentEmptyDocument when its first line grows', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('moves the bar under a greeting that arrives without a new render', () => {
    const observed = observeResizes()
    const { container } = draw()
    const doc = container.querySelector('.doc') as HTMLElement
    const handle = container.querySelector('.dochandle') as HTMLElement
    doc.innerHTML = '<div data-slate-editor="true"><p>A greeting</p></div>'
    vi.spyOn(doc, 'getBoundingClientRect').mockReturnValue({ top: 0 } as DOMRect)
    vi.spyOn(doc.querySelector('p')!, 'getBoundingClientRect').mockReturnValue({
      bottom: 96,
    } as DOMRect)

    observed.get(doc)?.([], {} as ResizeObserver)

    expect(handle.style.transform).toBe('translateY(100px)')
  })
})

describe('AgentEmptyDocument for fingers', () => {
  afterEach(() => setDevice('computer'))

  it.each([
    { device: 'computer' as const, place: 'translateY(144px)' },
    { device: 'phone' as const, place: '' },
  ])('follows the text on a $device, or rests below it: "$place"', (told) => {
    setDevice(told.device)
    const { container } = draw({ headerClearancePx: 52 })
    fireEvent(document, new Event('selectionchange'))
    const handle = container.querySelector('.dochandle') as HTMLElement
    expect(handle.style.transform).toBe(told.place)
  })
})

describe('AgentEmptyDocument when the keyboard takes its room', () => {
  const box = (top: number, bottom: number) => ({ top, bottom, height: bottom - top }) as DOMRect

  afterEach(() => {
    vi.unstubAllGlobals()
    setDevice('computer')
  })

  it('keeps the caret above the bar', () => {
    setDevice('phone')
    const observed = observeResizes()
    const { container } = draw()
    const doc = container.querySelector('.doc') as HTMLElement
    vi.spyOn(doc, 'getBoundingClientRect').mockReturnValue(box(0, 400))
    Range.prototype.getBoundingClientRect = () => box(480, 500)
    doc.textContent = 'a line'
    window.getSelection()?.collapse(doc.firstChild, 6)

    observed.get(doc)?.([], {} as ResizeObserver)

    expect(doc.scrollTop).toBe(108)
    window.getSelection()?.removeAllRanges()
  })
})

describe('AgentEmptyDocument header clearance', () => {
  it('positions the handle below the overlay header when headerClearancePx is set', () => {
    const { container } = draw({ headerClearancePx: 52 })

    const handle = container.querySelector('.dochandle') as HTMLElement
    expect(handle.style.transform).toBe('translateY(144px)')
  })

  it('matches the pre-existing placement when no overlay header is present', () => {
    const { container } = draw()

    const handle = container.querySelector('.dochandle') as HTMLElement
    expect(handle.style.transform).toBe('translateY(92px)')
  })
})

describe('AgentEmptyDocument selectionchange gating', () => {
  const FALLBACK_TRANSFORM = 'translateY(92px)'

  function giveMeasurableLastLine(container: HTMLElement, bottom: number) {
    const doc = container.querySelector('.doc') as HTMLElement
    vi.spyOn(doc, 'getBoundingClientRect').mockReturnValue({ top: 0 } as DOMRect)
    const editable = document.createElement('div')
    editable.setAttribute('data-slate-editor', 'true')
    const p = document.createElement('p')
    p.textContent = 'a line'
    vi.spyOn(p, 'getBoundingClientRect').mockReturnValue({ bottom } as DOMRect)
    editable.appendChild(p)
    doc.appendChild(editable)
    return doc
  }

  function handleTransform(container: HTMLElement): string {
    return (container.querySelector('.dochandle') as HTMLElement).style.transform
  }

  function selectContentsOf(node: Node) {
    const range = document.createRange()
    range.selectNodeContents(node)
    const selection = window.getSelection()
    selection?.removeAllRanges()
    selection?.addRange(range)
  }

  it('ignores a selectionchange whose selection is outside this document', () => {
    const { container } = draw()
    giveMeasurableLastLine(container, 300)
    expect(handleTransform(container)).toBe(FALLBACK_TRANSFORM)

    const outside = document.createElement('div')
    outside.textContent = 'elsewhere'
    document.body.appendChild(outside)
    try {
      selectContentsOf(outside)
      for (let i = 0; i < 20; i++) fireEvent(document, new Event('selectionchange'))

      expect(handleTransform(container)).toBe(FALLBACK_TRANSFORM)
    } finally {
      document.body.removeChild(outside)
      window.getSelection()?.removeAllRanges()
    }
  })

  it('still re-places the handle when the selection is inside this document', () => {
    const { container } = draw()
    const doc = giveMeasurableLastLine(container, 300)
    expect(handleTransform(container)).toBe(FALLBACK_TRANSFORM)

    try {
      selectContentsOf(doc)
      fireEvent(document, new Event('selectionchange'))

      expect(handleTransform(container)).toBe('translateY(304px)')
    } finally {
      window.getSelection()?.removeAllRanges()
    }
  })
})

describe('AgentEmptyDocument keeps the caret and its handle in view', () => {
  const box = (top: number, bottom: number) => ({ top, bottom, height: bottom - top }) as DOMRect

  function typeAt(caretBottom: number) {
    const { container } = draw()
    const scroller = container.querySelector('.docwrap') as HTMLElement
    const handle = container.querySelector('.dochandle') as HTMLElement
    const doc = container.querySelector('.doc') as HTMLElement
    vi.spyOn(scroller, 'getBoundingClientRect').mockReturnValue(box(0, 600))
    vi.spyOn(handle, 'getBoundingClientRect').mockReturnValue(box(0, 40))
    Range.prototype.getBoundingClientRect = () => box(caretBottom - 20, caretBottom)
    doc.textContent = 'a line'
    window.getSelection()?.collapse(doc.firstChild, 6)
    fireEvent(document, new Event('selectionchange'))
    window.getSelection()?.removeAllRanges()
    return scroller
  }

  it('scrolls until the handle under the caret line is visible', () => {
    expect(typeAt(600).scrollTop).toBe(52)
  })

  it('leaves the scroll alone while the caret has room below it', () => {
    expect(typeAt(300).scrollTop).toBe(0)
  })
})

describe('AgentEmptyDocument stop control', () => {
  it('queues the document while a turn runs, and stops when it is empty', () => {
    const onSubmit = vi.fn()
    const onStop = vi.fn()
    const typed = draw({ hasText: true, working: true, canStop: true, onSubmit, onStop })

    fireEvent.click(screen.getByRole('button', { name: 'Queue this message' }))
    expect(onSubmit).toHaveBeenCalled()
    expect(onStop).not.toHaveBeenCalled()
    typed.unmount()

    draw({ working: true, canStop: true, onStop })
    const stop = screen.getByRole('button', { name: 'Stop this turn' })
    expect(stop.className).toMatch(/\bhalt\b/)
    fireEvent.click(stop)
    expect(onStop).toHaveBeenCalled()
  })

  it('sends the document when there is no running turn to stop', () => {
    const onSubmit = vi.fn()
    draw({ hasText: true, onSubmit })

    const button = screen.getByRole('button', { name: 'Send prompt' })
    expect(button).toBeEnabled()
    fireEvent.click(button)
    expect(onSubmit).toHaveBeenCalled()
  })
})

describe('AgentEmptyDocument hasText', () => {
  it.each([
    ['is inert while the box is empty', false],
    ['sends once the box holds text', true],
  ])('%s', (_name, hasText) => {
    draw({ hasText })

    const button = screen.getByRole<HTMLButtonElement>('button', { name: 'Send prompt' })
    expect(button.disabled).toBe(!hasText)
  })
})

describe('AgentEmptyDocument banner overlay', () => {
  it('renders the banner inside the handle in place of the control row when one is given', () => {
    const { container } = draw({
      banner: createElement('div', { 'data-testid': 'stub-signpost' }, 'Resume the provider'),
      controls: createElement('span', { 'data-testid': 'stub-controls' }),
    })

    const handle = container.querySelector('.dochandle') as HTMLElement
    expect(handle.querySelector('[data-testid="stub-signpost"]')).not.toBeNull()
    expect(handle.querySelector('.grp')).toBeNull()
    expect(handle.querySelector('[data-testid="stub-controls"]')).toBeNull()
    expect(screen.queryByRole('button', { name: 'Send prompt' })).toBeNull()
  })

  it('renders the ordinary control row, unchanged, when no banner is given', () => {
    const { container } = draw({
      controls: createElement('span', { 'data-testid': 'stub-controls' }),
    })

    const handle = container.querySelector('.dochandle') as HTMLElement
    expect(handle.querySelector('.grp')).not.toBeNull()
    expect(handle.querySelector('[data-testid="stub-controls"]')).not.toBeNull()
    expect(screen.getByRole('button', { name: 'Send prompt' })).toBeInTheDocument()
  })

  it('positions the handle the same way whether or not a banner occupies it', () => {
    const withoutBanner = draw()
    const withBanner = draw({
      banner: createElement('div', null, 'Resume the provider'),
    })

    const handleWithout = withoutBanner.container.querySelector('.dochandle') as HTMLElement
    const handleWith = withBanner.container.querySelector('.dochandle') as HTMLElement
    expect(handleWith.style.transform).toBe(handleWithout.style.transform)
  })
})

describe('AgentEmptyDocument sending state', () => {
  it('shows a sending spinner once dispatched but not yet proven delivered, same as the dock composer', () => {
    const { container } = draw({ sending: true })

    const button = screen.getByRole('button', { name: 'Sending' })
    expect(button).toBeDisabled()
    expect(button.className).toMatch(/\boff\b/)
    expect(container.querySelector('[data-flicker-spinner]')).toBeInTheDocument()
  })

  it('stops a first prompt it can take back while that prompt is on its way', () => {
    draw({ sending: true, canStop: true })

    expect(screen.getByRole('button', { name: 'Stop this turn' })).toBeEnabled()
  })

  it('prefers the stop control over the sending spinner when both apply', () => {
    draw({ working: true, canStop: true, sending: true })

    expect(screen.getByRole('button', { name: 'Stop this turn' })).toBeInTheDocument()
    expect(screen.queryByRole('status')).toBeNull()
  })
})

describe('AgentEmptyDocument controls', () => {
  it('puts plus next to send in the one pill', () => {
    draw({ attach: createElement('button', { 'aria-label': 'Add to this message' }) })

    const plus = screen.getByRole('button', { name: 'Add to this message' })
    const send = screen.getByRole('button', { name: 'Send prompt' })
    expect(plus.nextElementSibling).toBe(send)
  })
})
