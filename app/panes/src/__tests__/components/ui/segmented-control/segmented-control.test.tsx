import { fireEvent, render, screen } from '@testing-library/react'
import { Tabs } from '@base-ui/react/tabs'
import { describe, expect, it, vi } from 'vitest'
import { SegmentedControl } from '@/components/ui/segmented-control/segmented-control'
import { SegmentedControlItem } from '@/components/ui/segmented-control/segmented-control-item'

function renderControl(onValueChange = vi.fn(), value = 'a') {
  render(
    <Tabs.Root value={value} onValueChange={onValueChange}>
      <Tabs.List render={<SegmentedControl />}>
        <Tabs.Tab value="a" render={<SegmentedControlItem />}>
          Alpha
        </Tabs.Tab>
        <Tabs.Tab value="b" render={<SegmentedControlItem size="sm" />}>
          Beta
        </Tabs.Tab>
      </Tabs.List>
    </Tabs.Root>,
  )

  return onValueChange
}

describe('SegmentedControl', () => {
  it.each([
    ['a', 'Alpha', 'Beta'],
    ['b', 'Beta', 'Alpha'],
  ])('with %s selected, only %s is selected', (value, selected, other) => {
    renderControl(vi.fn(), value)

    expect(screen.getByRole('tab', { name: selected })).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByRole('tab', { name: other })).toHaveAttribute('aria-selected', 'false')
  })

  it('reports the picked segment', () => {
    const onValueChange = renderControl()

    fireEvent.click(screen.getByRole('tab', { name: 'Beta' }))

    expect(onValueChange).toHaveBeenCalledWith('b', expect.anything())
  })
})
