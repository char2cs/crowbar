import { render } from '@testing-library/react'
import { describe, it, expect } from 'vitest'
import { useTabBarScroll } from '@/features/tabs/hooks/bar/use-tab-bar-scroll'

interface RowRect {
  left: number
  right: number
  top: number
}

interface Edges {
  isAtLeftEdge?: boolean
  isAtRightEdge?: boolean
  isAtTopEdge?: boolean
}

const BAR_HEIGHT = 44
const BAR_WIDTH = 400

function domRect(rect: RowRect): DOMRect {
  return {
    ...rect,
    bottom: rect.top + BAR_HEIGHT,
    width: BAR_WIDTH,
    height: BAR_HEIGHT,
    x: rect.left,
    y: rect.top,
    toJSON: () => ({}),
  }
}

function Probe({ rect, result }: { rect: RowRect; result: Edges }) {
  const { tabBarRef, isAtLeftEdge, isAtRightEdge, isAtTopEdge } = useTabBarScroll({
    sidebarPosition: 'left',
    draggedBufferId: null,
  })
  Object.assign(result, { isAtLeftEdge, isAtRightEdge, isAtTopEdge })
  function attach(el: HTMLDivElement | null) {
    if (el) el.getBoundingClientRect = () => domRect(rect)
    tabBarRef.current = el
  }
  return <div ref={attach} />
}

function renderWithRect(rect: RowRect) {
  const result: Edges = {}
  render(<Probe rect={rect} result={result} />)
  return result
}

describe('useTabBarScroll edge detection', () => {
  it.each([
    [
      'flags a tab bar at the window top-left (traffic-light zone)',
      { left: 0, right: 400, top: 0 },
      true,
      true,
    ],
    [
      'does NOT flag the lower pane of a vertical split as top edge',
      { left: 0, right: 400, top: 420 },
      true,
      false,
    ],
    [
      'does not flag left edge for a right-column pane',
      { left: 500, right: 900, top: 0 },
      false,
      true,
    ],
  ])('%s', (_name, rect, atLeft, atTop) => {
    const r = renderWithRect(rect)
    expect(r.isAtLeftEdge).toBe(atLeft)
    expect(r.isAtTopEdge).toBe(atTop)
  })
})
