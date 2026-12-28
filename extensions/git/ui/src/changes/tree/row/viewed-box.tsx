import { CheckBox } from '@/review/control/check-box'

interface ViewedBoxProps {
  path: string
  viewed: number
  total: number
  onToggle(): void
}

export function ViewedBox({ path, viewed, total, onToggle }: ViewedBoxProps) {
  const checked = viewed === total
  return (
    <CheckBox
      aria-label={`Viewed ${path}`}
      checked={checked}
      mixed={viewed > 0 && !checked}
      onChange={onToggle}
    />
  )
}
