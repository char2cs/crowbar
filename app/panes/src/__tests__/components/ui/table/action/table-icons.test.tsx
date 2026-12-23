import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import {
  BorderAllIcon,
  BorderBottomIcon,
  BorderLeftIcon,
  BorderNoneIcon,
  BorderRightIcon,
  BorderTopIcon,
} from '@/components/ui/table/action/table-icons'

describe('table border icons', () => {
  it.each([
    ['all', BorderAllIcon, 1],
    ['bottom', BorderBottomIcon, 1],
    ['left', BorderLeftIcon, 1],
    ['none', BorderNoneIcon, 0],
    ['right', BorderRightIcon, 1],
    ['top', BorderTopIcon, 1],
  ])('draws the %s icon with %i border path(s)', (_name, Icon, paths) => {
    const { container } = render(<Icon data-testid="icon" />)
    const svg = container.querySelector('svg')

    expect(svg).toHaveAttribute('aria-hidden', 'true')
    expect(container.querySelectorAll('path')).toHaveLength(paths)
    expect(container.querySelectorAll('rect').length).toBeGreaterThan(0)
  })

  it('passes extra props to the svg', () => {
    const { getByTestId } = render(<BorderAllIcon data-testid="icon" width={30} />)

    expect(getByTestId('icon')).toHaveAttribute('width', '30')
  })
})
