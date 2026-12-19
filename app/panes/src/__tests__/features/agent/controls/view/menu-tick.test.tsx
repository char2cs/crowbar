import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { MenuTick } from '@/features/agent/controls/view/menu-tick'

describe('MenuTick', () => {
  it.each([
    { shown: true, drawsCheck: true },
    { shown: false, drawsCheck: false },
  ])('draws a check mark only when shown is $shown', ({ shown, drawsCheck }) => {
    const { container } = render(<MenuTick shown={shown} />)
    expect(container.querySelector('svg') !== null).toBe(drawsCheck)
    expect(container.childElementCount).toBe(1)
  })
})
