import { useId } from 'react'
import { createPortal } from 'react-dom'
import { Button } from '@/review/control/button'
import { pageRoot } from './page-root'

interface ConfirmDialogProps {
  title: string
  description: string
  confirmLabel: string
  onConfirm(): void
  onCancel(): void
}

export function ConfirmDialog({
  title,
  description,
  confirmLabel,
  onConfirm,
  onCancel,
}: ConfirmDialogProps) {
  const titleId = useId()
  const descriptionId = useId()
  return createPortal(
    <div className="rv-overlay" onKeyDown={(event) => event.key === 'Escape' && onCancel()}>
      <div
        role="alertdialog"
        aria-modal
        aria-labelledby={titleId}
        aria-describedby={descriptionId}
        className="rv-dialog"
      >
        <h2 id={titleId} className="rv-dialog-title">
          {title}
        </h2>
        <p id={descriptionId} className="rv-dialog-description">
          {description}
        </p>
        <div className="rv-dialog-footer">
          <Button autoFocus pill variant="outline" size="sm" onClick={onCancel}>
            Cancel
          </Button>
          <Button pill variant="destructive" size="sm" onClick={onConfirm}>
            {confirmLabel}
          </Button>
        </div>
      </div>
    </div>,
    pageRoot(),
  )
}
