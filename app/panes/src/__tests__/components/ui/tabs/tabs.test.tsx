import { describe, it, expect, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import { Tab } from '@/components/ui/tabs/tabs'

type Variant = 'pill' | 'underline' | 'ghost'

function renderTab(props: React.ComponentProps<typeof Tab> = {}) {
  render(<Tab {...props}>Athas test</Tab>)

  return screen.getByRole('button', { name: 'Athas test' })
}

describe('Tab mouse handling', () => {
  it.each([
    ['without a caller handler', undefined, 0],
    ['with a caller handler that leaves the event alone', vi.fn(), 1],
    [
      'with a caller handler that prevents default',
      vi.fn((e: React.MouseEvent) => e.preventDefault()),
      1,
    ],
  ])('prevents the mousedown default %s', (_name, onMouseDown, calls) => {
    const button = renderTab({ onMouseDown })

    const notPrevented = fireEvent.mouseDown(button)

    expect(notPrevented).toBe(false)
    expect(onMouseDown?.mock.calls.length ?? 0).toBe(calls)
  })

  it('a click still activates the tab after the mousedown default was prevented', () => {
    const onClick = vi.fn()
    const button = renderTab({ onClick })

    fireEvent.mouseDown(button)
    fireEvent.mouseUp(button)
    fireEvent.click(button)

    expect(onClick).toHaveBeenCalledTimes(1)
  })
})

describe('Tab underline bar', () => {
  it.each<[Variant, boolean, boolean]>([
    ['underline', true, true],
    ['underline', false, false],
    ['ghost', true, false],
    ['pill', true, false],
  ])('variant %s active=%s shows the bar: %s', (variant, isActive, shown) => {
    renderTab({ variant, isActive })

    expect(screen.queryByTestId('tab-underline') !== null).toBe(shown)
  })
})
