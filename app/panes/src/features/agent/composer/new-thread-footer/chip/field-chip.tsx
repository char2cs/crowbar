import { FIELD_FOCUS_CLASS } from '@/components/ui/input/input'
import { Switch } from '@/components/ui/toggle/switch'
import { cn } from '@/lib/styling/class-names'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import type { ChoiceEnd } from '@/features/agent/composer/new-thread-footer/choice-end'
import { SelectChip } from '@/features/agent/composer/new-thread-footer/chip/select-chip'
import type { ClaimOpen } from '@/features/agent/composer/new-thread-footer/chip/claim-open'
import { LITERAL_TEXT } from '@/lib/interaction/literal-text'

interface FieldChipProps {
  extensionId: string
  field: SlotField
  value: FieldValue
  target: { spaceId: string; folderId: string }
  onChange: (value: FieldValue) => void
  claimOpen?: ClaimOpen
  onDone: (value: FieldValue, end: ChoiceEnd) => void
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
      className={cn(
        'chip inline-flex min-w-0 items-center gap-1 rounded-md has-focus-visible:ring-inset',
        FIELD_FOCUS_CLASS,
      )}
      data-invalid={!matches(field.pattern, text) || undefined}
    >
      <span className="text-muted-foreground">{field.label}</span>
      <input
        {...LITERAL_TEXT}
        aria-label={field.label}
        className="w-32 min-w-0 bg-transparent outline-none"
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
