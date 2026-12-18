import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { EdgeDissolve } from '@/components/ui/decoration/edge-dissolve'

const BLURS = ['1px', '2px', '4px', '8px', '16px', '32px', '64px'].map((px) => `blur(${px})`)

function renderRoot(edge: 'top' | 'bottom', height = 100) {
  render(<EdgeDissolve edge={edge} height={height} />)

  return screen.getByTestId('edge-dissolve')
}

describe('EdgeDissolve', () => {
  it('is purely decorative: hidden from the a11y tree and never intercepts pointer events', () => {
    const root = renderRoot('top')

    expect(root).toHaveAttribute('aria-hidden', 'true')
    expect(root).toHaveStyle({ pointerEvents: 'none' })
  })

  it.each([
    ['bottom', { bottom: '0px' }, false],
    ['top', { top: '0px' }, true],
  ] as const)('anchors the %s edge and flips only the top one', (edge, anchor, flipped) => {
    const root = renderRoot(edge)

    expect(root).toHaveStyle(anchor)
    expect(/scaleY\(-1\)/.test(root.style.transform)).toBe(flipped)
  })

  it.each([100, 120])('sizes itself to the given height %i', (height) => {
    expect(renderRoot('top', height)).toHaveStyle({ height: `${height}px` })
  })

  it('layers blur bands from subtle to heavy', () => {
    const layers = Array.from(renderRoot('top').children) as HTMLElement[]

    expect(layers.map((layer) => layer.style.backdropFilter)).toEqual(BLURS)
  })
})
