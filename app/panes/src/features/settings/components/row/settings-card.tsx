import type React from 'react'
import { cn } from '@/lib/styling/class-names'
import { IS_MOBILE } from '@/lib/bridge/platform'

interface SettingsCardProps {
  children: React.ReactNode
  className?: string
}

export function SettingsCard({ children, className }: SettingsCardProps) {
  if (!IS_MOBILE) return <div className={cn('space-y-2', className)}>{children}</div>
  return (
    <div
      data-settings-card=""
      className={cn('divide-y divide-border overflow-hidden rounded-xl bg-muted', className)}
    >
      {children}
    </div>
  )
}
