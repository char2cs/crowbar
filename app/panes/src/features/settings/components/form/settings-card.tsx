import type React from 'react'
import { cn } from '@/lib/styling/class-names'

interface SettingsCardProps {
  children: React.ReactNode
  className?: string
}

export function SettingsCard({ children, className }: SettingsCardProps) {
  return <div className={cn('space-y-2', className)}>{children}</div>
}
