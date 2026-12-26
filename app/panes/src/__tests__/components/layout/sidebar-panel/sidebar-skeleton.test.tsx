import { render } from '@testing-library/react'
import { describe, it, expect } from 'vitest'
import { SidebarSkeleton } from '@/components/layout/sidebar-panel/sidebar-skeleton'

describe('SidebarSkeleton', () => {
  it('draws two summary rows, a divider and two groups of placeholder rows', () => {
    const { container } = render(<SidebarSkeleton />)

    const skeletons = container.querySelectorAll('[data-slot="skeleton"]')
    expect(skeletons).toHaveLength(2 * 3 + 2 * (2 + 2 * 2))
  })
})
