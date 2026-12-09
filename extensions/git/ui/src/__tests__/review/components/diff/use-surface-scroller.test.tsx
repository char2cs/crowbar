import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { ScrollMemory } from '@/review/components/diff/scroll-memory'
import { useSurfaceScroller } from '@/review/components/diff/use-surface-scroller'

const MAX_SCROLL = 1000

let scrollTop = 0

Object.defineProperty(HTMLElement.prototype, 'scrollTop', {
  configurable: true,
  get: () => scrollTop,
  set: (value: number) => {
    scrollTop = Math.min(value, MAX_SCROLL)
  },
})

function Harness({ itemCount, memory }: { itemCount: number; memory: ScrollMemory }) {
  const mark = useSurfaceScroller('ws-1', itemCount, memory)
  return <div ref={mark} data-testid="scroller" />
}

afterEach(() => {
  scrollTop = 0
})

describe('useSurfaceScroller', () => {
  it('marks the scrolling element so the viewer can be found', () => {
    render(<Harness itemCount={0} memory={new ScrollMemory()} />)

    expect(screen.getByTestId('scroller').hasAttribute('data-review-code-view-scroller')).toBe(true)
  })

  it('restores the offset of the review once it has items', () => {
    const memory = new ScrollMemory()
    memory.remember('ws-1', 80)
    const { rerender } = render(<Harness itemCount={0} memory={memory} />)
    expect(scrollTop).toBe(0)

    rerender(<Harness itemCount={2} memory={memory} />)

    expect(scrollTop).toBe(80)
  })
})
