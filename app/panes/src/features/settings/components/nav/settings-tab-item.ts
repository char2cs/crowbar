import type * as React from 'react'
import type { SettingsTab } from '@/features/window/stores/ui/settings-tab'

export interface SettingsTabItem {
  id: SettingsTab
  label: string
  icon: React.ComponentType<{
    size?: string | number
    className?: string
    weight?: 'regular' | 'duotone'
  }>
}
