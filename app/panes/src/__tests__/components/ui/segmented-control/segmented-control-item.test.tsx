import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { SegmentedControlItem } from '@/components/ui/segmented-control/segmented-control-item'

describe('SegmentedControlItem', () => {
  it.each([['sm'], ['default'], ['lg']] as const)('renders a %s button segment', (size) => {
    render(<SegmentedControlItem size={size}>Item</SegmentedControlItem>)

    const item = screen.getByRole('button', { name: 'Item' })

    expect(item).toHaveAttribute('type', 'button')
    expect(item).toHaveAttribute('data-slot', 'segmented-control-item')
  })

  it('keeps the host element when rendered through a custom one', () => {
    render(<SegmentedControlItem render={<a href="/x" />}>Link</SegmentedControlItem>)

    expect(screen.getByRole('link', { name: 'Link' })).not.toHaveAttribute('type')
  })
})
