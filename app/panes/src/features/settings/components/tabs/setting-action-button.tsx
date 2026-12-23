import type { ReactNode } from 'react'
import { Button } from '@/components/ui/button/button'

interface SettingActionButtonProps {
  variant?: 'outline' | 'destructive'
  disabled?: boolean
  ariaLabel?: string
  onClick: () => void
  children: ReactNode
}

export function SettingActionButton({
  variant = 'outline',
  disabled,
  ariaLabel,
  onClick,
  children,
}: SettingActionButtonProps) {
  return (
    <Button
      type="button"
      variant={variant}
      size="sm"
      aria-label={ariaLabel}
      disabled={disabled}
      onClick={onClick}
    >
      {children}
    </Button>
  )
}
