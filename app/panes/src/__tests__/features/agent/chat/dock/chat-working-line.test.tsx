import { act, fireEvent, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import { ChatWorkingLine } from '@/features/agent/chat/dock/chat-working-line'
import { drawTranscript } from '@/__tests__/__fixtures__/transcript/agent-transcript'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { rect } from '@/__tests__/__fixtures__/transcript/transcript-layout'

const originalRect = HTMLElement.prototype.getBoundingClientRect

beforeEach(() => {
  HTMLElement.prototype.getBoundingClientRect = () => ({ ...rect, toJSON: () => rect }) as DOMRect
  resetChatStore()
})

afterEach(() => {
  HTMLElement.prototype.getBoundingClientRect = originalRect
})

function liveTurn() {
  const l = ledger()
  const call = (toolId: string, phase: 'pre' | 'post' | 'fail') =>
    l.row('tool_call', { toolId, phase, kind: 'execute', target: toolId }, { turnId: 'turn-1' })
  const push = (...rows: LedgerRow[]) => act(() => seedFeed('chat-1', rows))
  seedFeed('chat-1', [l.prompt('r1', 'go'), l.start('turn-1', 'r1'), call('c1', 'pre')])
  drawTranscript({ working: true, tail: <ChatWorkingLine chatId="chat-1" /> })
  return { l, call, push }
}

const liveToggle = () => screen.getByRole('button', { name: /Working for/ })
const toggles = () =>
  [...document.querySelectorAll('[aria-expanded]:not([aria-label])')].map((el) =>
    el.getAttribute('aria-expanded'),
  )

describe('ChatWorkingLine', () => {
  it.each([
    ['a parallel call that started before it was opened', 'before'],
    ['a parallel call that started after it was opened', 'after'],
  ])('stays open when its first call fails beside %s', (_, started) => {
    const { call, push } = liveTurn()
    if (started === 'before') push(call('c2', 'pre'))
    fireEvent.click(liveToggle())
    if (started === 'after') push(call('c2', 'pre'))

    push(call('c1', 'fail'))

    expect(liveToggle()).toHaveAttribute('aria-expanded', 'true')
  })

  it('stays open when the second call arrives and the first fails in one batch', () => {
    const { call, push } = liveTurn()
    fireEvent.click(liveToggle())

    push(call('c2', 'pre'), call('c1', 'fail'))

    expect(liveToggle()).toHaveAttribute('aria-expanded', 'true')
  })

  it('leaves both halves open when a call in the middle fails', () => {
    const { call, push } = liveTurn()
    push(call('c2', 'pre'))
    fireEvent.click(liveToggle())
    push(call('c3', 'pre'))

    push(call('c2', 'fail'))

    expect(toggles()).toEqual(['true', 'true'])
  })

  it('stays closed once closed, and the next block after words starts closed', () => {
    const { l, call, push } = liveTurn()
    fireEvent.click(liveToggle())
    fireEvent.click(liveToggle())
    push(call('c2', 'pre'), call('c1', 'fail'))
    expect(liveToggle()).toHaveAttribute('aria-expanded', 'false')

    fireEvent.click(liveToggle())
    push(call('c2', 'post'))
    push(l.text('turn-1', 'm1', 0, 'Next.'), call('c3', 'pre'))
    expect(liveToggle()).toHaveAttribute('aria-expanded', 'false')
  })

  it('does not open its neighbour when a finished group is opened', () => {
    const { l, call, push } = liveTurn()
    push(call('c1', 'post'), call('c2', 'fail'), call('c3', 'post'))
    push(l.text('turn-1', 'm1', 0, 'Done.'))

    fireEvent.click(screen.getAllByRole('button', { name: /Worked for/ })[0]!)

    expect(toggles()).toEqual(['true', 'false'])
  })
})

describe('ChatWorkingLine on a phone', () => {
  const PHONE = 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X)'

  beforeEach(() => {
    vi.spyOn(navigator, 'userAgent', 'get').mockReturnValue(PHONE)
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  const strip = () => screen.getByTestId('agent-activity-strip')
  const earlier = () => screen.queryByRole('button', { name: /earlier step/ })

  const read = () =>
    screen
      .getAllByTestId('agent-activity-tool')
      .map((step) => step.getAttribute('aria-label') ?? '')

  const follows = (above: Node, below: Node) =>
    Boolean(above.compareDocumentPosition(below) & Node.DOCUMENT_POSITION_FOLLOWING)

  it('stands the finished steps above the live line, and what runs only in it', () => {
    const { call, push } = liveTurn()
    push(call('c1', 'post'), call('c2', 'pre'), call('c2', 'post'), call('c3', 'pre'))

    expect(read()).toEqual(['Ran c1', 'Ran c2'])
    expect(strip().textContent).toContain('c3')
    expect(strip().querySelector('[aria-expanded]')).toBeNull()
    expect(follows(screen.getAllByTestId('agent-activity-tool').at(-1)!, strip())).toBe(true)
  })

  it('keeps words that arrive between steps in their place', () => {
    const { l, call, push } = liveTurn()
    push(call('c1', 'post'))
    push(l.text('turn-1', 'm1', 0, 'Next.'))
    push(call('c2', 'pre'), call('c2', 'post'), call('c3', 'pre'))

    const [first, second] = screen.getAllByTestId('agent-activity-tool')
    const words = screen.getByText('Next.')
    expect(read()).toEqual(['Ran c1', 'Ran c2'])
    expect(follows(first!, words)).toBe(true)
    expect(follows(words, second!)).toBe(true)
  })

  it.each([
    [5, 5, null],
    [6, 5, '1 earlier step'],
    [3000, 5, '2995 earlier steps'],
  ])('of %i finished steps draws %i', (count, drawn, words) => {
    const { call, push } = liveTurn()
    const calls = Array.from({ length: count }, (_, at) => at + 1)
    push(...calls.flatMap((at) => [call(`c${at}`, 'pre'), call(`c${at}`, 'post')]))

    expect(screen.getAllByTestId('agent-activity-tool')).toHaveLength(drawn)
    expect(read().at(-1)).toBe(`Ran c${count}`)
    expect(earlier()?.textContent ?? null).toBe(words)
  })

  it('draws all of them after a tap on the earlier ones', () => {
    const { call, push } = liveTurn()
    const calls = [1, 2, 3, 4, 5, 6, 7]
    push(...calls.flatMap((at) => [call(`c${at}`, 'pre'), call(`c${at}`, 'post')]))

    fireEvent.click(earlier()!)
    expect(read()).toEqual(calls.map((at) => `Ran c${at}`))
  })

  it('folds the steps into one row when the turn is over', () => {
    const { l, call, push } = liveTurn()
    push(call('c1', 'post'), call('c2', 'pre'), call('c2', 'post'))
    push(l.end('turn-1'))

    expect(screen.queryAllByTestId('agent-activity-tool')).toHaveLength(0)
    const fold = screen.getByRole('button', { name: /Worked for.*2 steps/ })
    fireEvent.click(fold)
    expect(read()).toEqual(['Ran c1', 'Ran c2'])
  })
})
