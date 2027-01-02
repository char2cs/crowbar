import type { ReactNode } from 'react'
import { keepFocus } from '@/lib/interaction/keep-focus'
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
          onMouseDown={keepFocus}
          onClick={onClick}
        >
          {children}
        </button>
      }
    />
  )
}
