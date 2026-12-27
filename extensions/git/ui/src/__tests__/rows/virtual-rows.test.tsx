import { act, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { VirtualRows } from '@/rows/virtual-rows'

const ROW = 20

const FRAME = 200

let scrolled = 0
let laidOut: () => void = () => undefined

function layout(this: HTMLElement): DOMRect {
  if (this.dataset.testid === 'frame') return new DOMRect(0, 0, 100, FRAME)
  if (this.style.transform) return new DOMRect(0, 0, 100, this.childElementCount * ROW)
  return new DOMRect(0, -scrolled, 100, 0)
}

class Observer {
  constructor(update: () => void) {
    laidOut = update
  }
  observe() {}
  disconnect() {}
}

beforeEach(() => {
  scrolled = 0
  vi.stubGlobal('ResizeObserver', Observer)
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(layout)
})

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

function show(count: number) {
  return render(
    <div data-testid="frame">
      <VirtualRows count={count}>{(index) => <p key={index}>row {index}</p>}</VirtualRows>
    </div>,
  )
}

function shownRows(): string[] {
  return screen.queryAllByText(/^row/).map((row) => row.textContent ?? '')
}

describe('VirtualRows', () => {
  it('draws only the rows near the screen of a list as tall as all of them', () => {
    show(100_000)

    expect(shownRows()).toHaveLength(30)
    expect(screen.getByText('row 0').parentElement?.parentElement?.style.height).toBe('2000000px')
  })

  it.each([
    { name: 'scrolling', announce: () => document.dispatchEvent(new Event('scroll')) },
    { name: 'a change of the layout', announce: () => laidOut() },
    { name: 'another window size', announce: () => window.dispatchEvent(new Event('resize')) },
  ])('follows $name', ({ announce }) => {
    show(100_000)
    scrolled = 1_000_000

    act(announce)

    expect(shownRows()[0]).toBe('row 49980')
    expect(shownRows()).toHaveLength(50)
  })

  it('draws every row of a short list, and no row that is gone', () => {
    const { rerender } = show(3)
    expect(shownRows()).toEqual(['row 0', 'row 1', 'row 2'])

    rerender(
      <div data-testid="frame">
        <VirtualRows count={1}>{(index) => <p key={index}>row {index}</p>}</VirtualRows>
      </div>,
    )

    expect(shownRows()).toEqual(['row 0'])
  })
})
