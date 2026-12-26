import { SidebarToggleIcon } from '@/components/ui/sidebar/sidebar-toggle-icon'
import React from 'react'
import { Button } from '@/components/ui/button/button'
import { cn } from '@/lib/styling/class-names'

interface TabNavigationButtonsProps {
  isBottomPane: boolean
  sidebarOpen: boolean
  sidebarPosition: 'left' | 'right'
  onToggleSidebar: () => void
}

const TabNavigationButtons = React.memo(function TabNavigationButtons({
  isBottomPane,
  sidebarOpen,
  sidebarPosition,
  onToggleSidebar,
}: TabNavigationButtonsProps) {
  if (isBottomPane) return null
  return (
    <Button
      onClick={onToggleSidebar}
      variant="ghost"
      size="icon-sm"
      className={cn(
        'shrink-0 rounded-sm text-muted-foreground hover:bg-sidebar-element-hover',
        sidebarPosition === 'right' && 'scale-x-[-1]',
      )}
      tooltip={sidebarOpen ? 'Hide Sidebar' : 'Show Sidebar'}
      tooltipSide="bottom"
      aria-label={sidebarOpen ? 'Hide sidebar' : 'Show sidebar'}
    >
      <SidebarToggleIcon />
    </Button>
  )
})

export default TabNavigationButtons
