import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { followLongPress } from '@/entries/surface/follow-long-press'
import type { ShellPart } from '@/sdk/around/shell-part'

const HELD_MS = 600

let row: HTMLElement
let stop: () => void = () => undefined
const onMenu = vi.fn((event: Event) => event.preventDefault())

function follow(parts: ShellPart[]) {
  stop = followLongPress({ onShellDraws: (listener) => (listener(parts), () => undefined) })
}

function touch(type: string, clientY = 20): Event {
  const event = new Event(type, { bubbles: true, cancelable: true })
  Object.assign(event, { touches: [{ clientX: 10, clientY, target: row }] })
  row.dispatchEvent(event)
  return event
}

beforeEach(() => {
  vi.useFakeTimers()
  row = document.body.appendChild(document.createElement('div'))
  row.addEventListener('contextmenu', onMenu)
})

afterEach(() => {
  stop()
  row.remove()
  onMenu.mockClear()
  vi.useRealTimers()
})

describe('followLongPress', () => {
  it('opens the menu of what is held, and the finger that leaves presses nothing', () => {
    follow(['menu'])
    touch('touchstart')
    vi.advanceTimersByTime(HELD_MS)
    expect(onMenu).toHaveBeenCalledOnce()
    expect(onMenu.mock.calls[0]?.[0]).toMatchObject({ clientX: 10, clientY: 20 })
    expect(touch('touchend').defaultPrevented).toBe(true)
  })

  it.each([
    { name: 'a tap', parts: ['menu' as const], then: () => touch('touchend') },
    { name: 'a scroll', parts: ['menu' as const], then: () => touch('touchmove', 60) },
    { name: 'a hold where the shell draws no menu', parts: [], then: () => undefined },
  ])('opens none for $name', ({ parts, then }) => {
    follow(parts)
    touch('touchstart')
    then()
    vi.advanceTimersByTime(HELD_MS)
    expect(onMenu).not.toHaveBeenCalled()
  })
})
