import { CheckBox } from '@/review/control/check-box'

interface ViewedToggleProps {
  viewed: boolean
  onToggle(): void
}

export function ViewedToggle({ viewed, onToggle }: ViewedToggleProps) {
  return (
    <label className="rv-viewed-toggle">
      <CheckBox checked={viewed} onChange={onToggle} />
      Viewed
    </label>
  )
}
