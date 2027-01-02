import type { ReactNode } from 'react'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'

interface TrayIconButtonProps {
  tip: string
  label: string
  disabled?: boolean
  onClick: () => void
  children: ReactNode
}

export function TrayIconButton({ tip, label, disabled, onClick, children }: TrayIconButtonProps) {
  return (
    <WithTooltip
      content={tip}
      trigger={
        <button
          type="button"
          className="tray-remove"
          aria-label={label}
          disabled={disabled}
          onClick={onClick}
        >
          {children}
        </button>
      }
    />
  )
}
