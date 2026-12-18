import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import TabNavigationButtons from '@/features/tabs/components/control/tab-navigation-buttons'

describe('TabNavigationButtons', () => {
  it.each([
    [true, 'Hide sidebar'],
    [false, 'Show sidebar'],
  ])('with the sidebar open=%s the button reads "%s" and toggles it', (sidebarOpen, label) => {
    const onToggleSidebar = vi.fn()
    render(
      <TabNavigationButtons
        isBottomPane={false}
        sidebarOpen={sidebarOpen}
        sidebarPosition="left"
        onToggleSidebar={onToggleSidebar}
      />,
    )

    fireEvent.click(screen.getByRole('button', { name: label }))

    expect(onToggleSidebar).toHaveBeenCalledTimes(1)
  })

  it('is absent in the bottom pane', () => {
    render(
      <TabNavigationButtons
        isBottomPane
        sidebarOpen
        sidebarPosition="left"
        onToggleSidebar={vi.fn()}
      />,
    )

    expect(screen.queryByRole('button')).toBeNull()
  })
})
