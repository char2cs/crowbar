import { useId, type KeyboardEvent, type ReactNode } from 'react'
import { classNames } from '@/review/control/class-names'

interface TabItem<Value extends string> {
  value: Value
  label: string
  badge?: ReactNode
}

interface SegmentedTabsProps<Value extends string> {
  label: string
  value: Value
  items: readonly TabItem<Value>[]
  onChange(value: Value): void
}

const STEP_KEYS: Readonly<Record<string, number>> = { ArrowRight: 1, ArrowLeft: -1 }

export function SegmentedTabs<Value extends string>({
  label,
  value,
  items,
  onChange,
}: SegmentedTabsProps<Value>) {
  const groupId = useId()
  const move = (event: KeyboardEvent, index: number) => {
    const step = STEP_KEYS[event.key]
    if (step === undefined) return
    event.preventDefault()
    const next = items[(index + step + items.length) % items.length]
    onChange(next.value)
    document.getElementById(`${groupId}-${next.value}`)?.focus()
  }

  return (
    <div role="tablist" aria-label={label} className="rv-segmented">
      {items.map((item, index) => (
        <button
          key={item.value}
          id={`${groupId}-${item.value}`}
          type="button"
          role="tab"
          aria-selected={item.value === value}
          tabIndex={item.value === value ? 0 : -1}
          className={classNames('rv-segmented-item', item.value === value && 'rv-selected')}
          onClick={() => onChange(item.value)}
          onKeyDown={(event) => move(event, index)}
        >
          <span className="rv-segmented-label">{item.label}</span>
          {item.badge}
        </button>
      ))}
    </div>
  )
}
