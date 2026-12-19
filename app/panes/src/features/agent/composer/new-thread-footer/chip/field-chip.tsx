<<<<<<< HEAD:app/panes/src/features/agent/composer/new-thread-footer/field-chip.tsx
import { Switch } from '@/components/ui/toggle/switch'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { FieldValue } from './field-value'
import { SelectChip } from './select-chip'
=======
import { Switch } from '@/components/ui/toggle/switch'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import { SelectChip } from '@/features/agent/composer/new-thread-footer/chip/select-chip'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/new-thread-footer/chip/field-chip.tsx

interface FieldChipProps {
  extensionId: string
  field: SlotField
  value: FieldValue
  target: { spaceId: string; folderId: string }
  onChange: (value: FieldValue) => void
}

function matches(pattern: string | undefined, text: string): boolean {
  if (!pattern || text === '') return true
  try {
    return new RegExp(pattern).test(text)
  } catch {
    return true
  }
}

function TextChip({ field, value, onChange }: FieldChipProps) {
  const text = String(value)
  return (
    <label
      className="chip inline-flex items-center gap-1"
      data-invalid={!matches(field.pattern, text) || undefined}
    >
      <span className="text-muted-foreground">{field.label}</span>
      <input
        aria-label={field.label}
        className="w-28 bg-transparent outline-none"
        value={text}
        placeholder={field.placeholder}
        aria-invalid={!matches(field.pattern, text)}
        onChange={(event) => onChange(event.target.value)}
      />
    </label>
  )
}

function ToggleChip({ field, value, onChange }: FieldChipProps) {
  return (
    <span className="chip inline-flex items-center gap-1.5">
      <span>{field.label}</span>
      <Switch size="sm" checked={value === true} onChange={onChange} aria-label={field.label} />
    </span>
  )
}

export function FieldChip(props: FieldChipProps) {
  const shape = props.field.kind
  if (shape.kind === 'text') return <TextChip {...props} />
  if (shape.kind === 'toggle') return <ToggleChip {...props} />
  return (
    <SelectChip
      {...props}
      source={shape.value}
      selection={shape.kind === 'multiselect' ? 'multiple' : 'single'}
    />
  )
}
