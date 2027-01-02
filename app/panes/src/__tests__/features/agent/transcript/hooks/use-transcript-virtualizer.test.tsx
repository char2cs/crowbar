import { renderHook, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { drawTranscript as draw } from '@/__tests__/__fixtures__/transcript/agent-transcript'
import { measureRows, observeResizes } from '@/__tests__/__fixtures__/transcript/transcript-layout'
import { chatStore } from '@/features/agent/stores/chat-store'
import { useTranscriptScroll } from '@/features/agent/transcript/hooks/pin/use-transcript-scroll'
import { useTranscriptVirtualizer } from '@/features/agent/transcript/hooks/use-transcript-virtualizer'

let restoreRows = () => {}
beforeEach(() => chatStore.setState({ feeds: {}, sending: {}, refused: {}, unanswered: {} }))
afterEach(() => {
  restoreRows()
  vi.unstubAllGlobals()
})

const seedPrompts = (n: number) => {
  const l = ledger()
  const rows = Array.from({ length: n }, (_, i) => l.prompt(`r${i}`, `prompt ${i}`))
  seedFeed('chat-1', rows)
}

const virtualizerOf = (rows: string[]) =>
  renderHook(() => {
    const scroll = useTranscriptScroll({ loadingHistory: false, arriving: false })
    return useTranscriptVirtualizer({ rows, itemOf: () => undefined, scroll })
  })

describe('useTranscriptVirtualizer', () => {
  it.each([
    ['a late correction leaves a list at its top', 0, 77, 0],
    ['a correction moves a list on its way', 300, 77, 377],
    ['a row that is asked for is reached from the top', 0, undefined, 400],
  ])('%s', (_, stands, adjustments, top) => {
    const { result } = virtualizerOf(['a'])
    const list = document.createElement('div')
    list.scrollTop = stands
    list.scrollTo = (({ top: to }: ScrollToOptions) => (list.scrollTop = to!)) as never
    const box = { scrollElement: list, options: {} } as never
    result.current.options.scrollToFn(adjustments ? stands : top, { adjustments }, box)
    expect(list.scrollTop).toBe(top)
  })

  it('counts the rows it is given and keys them by id', () => {
    const { result } = virtualizerOf(['a', 'b', 'c'])
    expect(result.current.options.count).toBe(3)
    expect(result.current.options.getItemKey(1)).toBe('b')
    expect(result.current.options.getItemKey(9)).toBe(9)
  })
})

describe('the first draw of a transcript', () => {
  it('draws one row past the screen, and the rest of the reach after it', () => {
    const drawn: number[] = []
    renderHook(() => {
      const scroll = useTranscriptScroll({ loadingHistory: false, arriving: false })
      const rows = useTranscriptVirtualizer({ rows: ['a'], itemOf: () => undefined, scroll })
      drawn.push(rows.options.overscan)
    })
    expect(drawn[0]).toBe(1)
    expect(drawn.at(-1)).toBe(12)
  })
})

describe('the transcript row layout', () => {
  it('stacks notice cards 10px apart and the row after them 12px below', () => {
    const l = ledger()
    const warn = (detail: string) => l.row('marker', { kind: 'warning', detail })
    seedFeed('chat-1', [warn('One. A'), warn('Two. B'), l.prompt('r1', 'hi')])
    restoreRows = measureRows({ row: 60, viewport: () => 600 })
    draw()
    const list = screen.getByTestId('agent-message-list')
    const rows = [...list.querySelectorAll<HTMLElement>('[data-index]')]
    expect(rows.slice(0, 2).map((row) => row.style.paddingBottom)).toEqual(['10px', '12px'])
  })

  it.each([
    [30, 800, 45],
    [150, 600, 8],
  ])(
    'keeps rows of %ipx drawn past the top edge of a %ipx view (at least %i)',
    (row, viewport, least) => {
      restoreRows = measureRows({ row, viewport })
      seedPrompts(300)
      draw()
      const drawn = screen.getByTestId('agent-message-list').querySelectorAll('[data-index]').length
      expect(drawn).toBeGreaterThanOrEqual(least)
    },
  )

  it('draws the newest rows on the commit that lands the opening', () => {
    restoreRows = measureRows({ row: 150, viewport: 600 })
    seedPrompts(40)
    draw()
    const list = screen.getByTestId('agent-message-list')
    expect(list.scrollTop).toBe(list.scrollHeight - 600)
    expect(screen.getByText('prompt 39')).toBeInTheDocument()
  })

  it('draws the newest rows when a chat opened parked gets its box', () => {
    const observed = observeResizes()
    const box = { viewport: 0 }
    restoreRows = measureRows({ row: 150, viewport: () => box.viewport })
    seedPrompts(40)
    draw()
    const list = screen.getByTestId('agent-message-list')
    box.viewport = 600
    observed.get(list)?.(
      [{ borderBoxSize: [{ inlineSize: 768, blockSize: 600 }] } as never],
      {} as ResizeObserver,
    )
    expect(list.scrollTop).toBe(list.scrollHeight - 600)
    expect(screen.getByText('prompt 39')).toBeInTheDocument()
  })
})
