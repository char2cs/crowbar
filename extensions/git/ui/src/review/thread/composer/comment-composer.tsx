import { useState, type KeyboardEvent } from 'react'
import { Button } from '@/review/control/basic/button'
import { onSubmitChord } from './on-submit-chord'

const COMPOSER_ROWS = 3

interface CommentComposerProps {
  title?: string
  placeholder?: string
  submitLabel?: string
  initialValue?: string
  onSubmit(body: string): void
  onCancel(): void
}

export function CommentComposer({
  title,
  placeholder = 'Leave a comment',
  submitLabel = 'Comment',
  initialValue = '',
  onSubmit,
  onCancel,
}: CommentComposerProps) {
  const [value, setValue] = useState(initialValue)
  const body = value.trim()

  const submit = () => {
    if (body) onSubmit(body)
  }

  const onKeyDown = (event: KeyboardEvent) => {
    onSubmitChord(event, submit)
    if (event.key === 'Escape') onCancel()
  }

  return (
    <div className="rv-composer">
      {title && <div className="rv-composer-title">{title}</div>}
      <textarea
        autoFocus
        rows={COMPOSER_ROWS}
        aria-label={title ?? placeholder}
        className="rv-textarea"
        placeholder={placeholder}
        value={value}
        onChange={(event) => setValue(event.target.value)}
        onKeyDown={onKeyDown}
      />
      <div className="rv-composer-footer">
        <Button pill variant="outline" size="sm" onClick={onCancel}>
          Cancel
        </Button>
        <Button pill size="sm" disabled={!body} onClick={submit}>
          {submitLabel}
        </Button>
      </div>
    </div>
  )
}
