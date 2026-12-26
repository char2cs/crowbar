import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { SidebarHeader } from '@/components/ui/sidebar/sidebar-header'

describe('SidebarHeader', () => {
  it.each([['test'], ['Projects']])('renders its children %s', (text) => {
    const { getByText } = render(<SidebarHeader>{text}</SidebarHeader>)

    expect(getByText(text)).toBeInTheDocument()
  })
})
