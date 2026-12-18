import * as React from 'react'
import type { SidebarContextProps } from '@/components/ui/sidebar/sidebar-context-props'

export const SidebarContext: React.Context<SidebarContextProps | null> =
  React.createContext<SidebarContextProps | null>(null)

export function useSidebar(): SidebarContextProps {
  const context = React.useContext(SidebarContext)

  if (!context) throw new Error('useSidebar must be used within a SidebarProvider.')

  return context
}

export function useSidebarOptional(): SidebarContextProps | null {
  return React.useContext(SidebarContext)
}
