import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { SidebarToggleIcon } from '@/components/ui/sidebar/sidebar-toggle-icon'

describe('SidebarToggleIcon', () => {
  it.each([['a'], ['b']])('renders an svg and forwards props (%s)', (id) => {
    const { getByTestId } = render(<SidebarToggleIcon data-testid={id} />)

    expect(getByTestId(id).tagName.toLowerCase()).toBe('svg')
  })
})
