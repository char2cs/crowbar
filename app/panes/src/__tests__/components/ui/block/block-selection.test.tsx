import { render } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { PlateElementProps } from 'platejs/react'
import { BlockSelection, blockSelectionVariants } from '@/components/ui/block/block-selection'

const selection = vi.hoisted(() => ({ selected: true }))

vi.mock('@platejs/selection/react', () => ({
  useBlockSelected: () => selection.selected,
}))

const propsFor = (key: string) => ({ plugin: { key } }) as unknown as PlateElementProps

describe('BlockSelection', () => {
  beforeEach(() => {
    selection.selected = true
  })

  it('draws the selection veil over a selected block', () => {
    const { container } = render(<BlockSelection {...propsFor('p')} />)

    expect(container.querySelector('[data-slot="block-selection"]')).not.toBeNull()
  })

  it('draws nothing over a block that is not selected', () => {
    selection.selected = false
    const { container } = render(<BlockSelection {...propsFor('p')} />)

    expect(container).toBeEmptyDOMElement()
  })

  it.each([['tr'], ['table']])('never veils a %s node', (key) => {
    const { container } = render(<BlockSelection {...propsFor(key)} />)

    expect(container).toBeEmptyDOMElement()
  })
})

describe('blockSelectionVariants', () => {
  it('styles an inactive veil differently from an active one', () => {
    expect(blockSelectionVariants({ active: false })).not.toBe(
      blockSelectionVariants({ active: true }),
    )
  })
})
