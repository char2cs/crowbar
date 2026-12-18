import { afterEach, describe, expect, it } from 'vitest'
import { cleanup, render } from '@testing-library/react'
import { PaneAccentRing } from '@/features/panes/components/frame/pane-accent-ring'
import { buildPaneAccentStyle } from '@/features/panes/lib/layout/pane-border'
import type { PanePosition } from '@/features/panes/types/pane/pane-position'

const interior: PanePosition = { atLeft: false, atTop: false, atRight: false, atBottom: false }

afterEach(cleanup)

function ring(state: 'shown' | 'hidden', position: PanePosition = interior) {
  const { container } = render(
    <PaneAccentRing
      position={position}
      sidebarPosition="left"
      sidebarOpen
      visible={state === 'shown'}
    />,
  )
  return container.querySelector('[data-pane-accent]') as HTMLElement
}

describe('PaneAccentRing', () => {
  it.each([
    ['shown', '1'],
    ['hidden', '0'],
  ] as const)('is %s at opacity %s', (state, opacity) => {
    expect(ring(state).style.opacity).toBe(opacity)
  })

  it('draws the accent border the pane geometry calls for', () => {
    const expected = buildPaneAccentStyle(interior, { side: 'left', open: true })
    const style = ring('shown').style
    expect(style.borderTop).toBe(expected.borderTop)
    expect(style.borderLeft).toBe(expected.borderLeft)
  })

  it('is decoration only: hidden from assistive tech', () => {
    expect(ring('shown')).toHaveAttribute('aria-hidden', 'true')
  })
})
