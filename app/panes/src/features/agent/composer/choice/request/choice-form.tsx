import { useId } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/composer/choice-form.tsx
import { Input } from '@/components/ui/input/input'
import { RadioGroupPrimitive, RadioPrimitive } from '@/components/ui/toggle/radio-group'
import { Switch } from '@/components/ui/toggle/switch'
import { shortFieldError } from '@/features/agent/composer/choice/ask/ask-form'
import { FIELD_KIND, type FormField } from '@/features/agent/composer/choice/flow/form-field'
import type { FormValues } from '@/features/agent/composer/choice/flow/form-values'
=======
import { Input } from '@/components/ui/input/input'
import { RadioGroupPrimitive, RadioPrimitive } from '@/components/ui/toggle/radio-group'
import { Switch } from '@/components/ui/toggle/switch'
import { shortFieldError } from '@/features/agent/composer/choice/ask/ask-form'
import { FIELD_KIND, type FormField } from '@/features/agent/composer/choice/flow/form-field'
import type { FormValues } from '@/features/agent/composer/choice/flow/form-values'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/choice/request/choice-form.tsx

interface FieldControlProps {
  field: FormField
  labelId: string
  value: string | boolean
  invalid: boolean
  busy: boolean
  onChange: (value: string | boolean) => void
  onLeave: () => void
}

function SwitchControl({ labelId, value, busy, onChange }: FieldControlProps) {
  return (
    <Switch
      aria-labelledby={labelId}
      checked={value === true}
      disabled={busy}
      onCheckedChange={onChange}
    />
  )
}

function SegmentControl({ field, labelId, value, busy, onChange, onLeave }: FieldControlProps) {
  const choose = (next: unknown) => {
    onChange(String(next))
    onLeave()
  }
  return (
    <RadioGroupPrimitive
      className="rq-seg"
      aria-labelledby={labelId}
      value={String(value)}
      onValueChange={choose}
    >
      {field.options?.map((option) => (
        <RadioPrimitive.Root
          key={option.value}
          value={option.value}
          disabled={busy}
          className="rq-seg-opt"
        >
          {option.label}
        </RadioPrimitive.Root>
      ))}
    </RadioGroupPrimitive>
  )
}

function TextControl({
  field,
  labelId,
  value,
  invalid,
  busy,
  onChange,
  onLeave,
}: FieldControlProps) {
  return (
    <Input
      aria-labelledby={labelId}
      aria-invalid={invalid || undefined}
      inputMode={field.kind === FIELD_KIND.text ? undefined : 'decimal'}
      value={String(value)}
      disabled={busy}
      onChange={(event) => onChange(event.target.value)}
      onBlur={onLeave}
    />
  )
}

function FieldControl(props: FieldControlProps) {
  if (props.field.kind === FIELD_KIND.boolean) return <SwitchControl {...props} />
  if (props.field.kind === FIELD_KIND.choice) return <SegmentControl {...props} />
  return <TextControl {...props} />
}

function FieldNote({ error, description }: { error: string; description?: string }) {
  if (error) {
    return (
      <span className="rq-field-error" role="alert">
        {error}
      </span>
    )
  }
  return description ? <span className="rq-field-help">{description}</span> : null
}

type FieldRowProps = Omit<FieldControlProps, 'invalid'> & { error: string }

function FieldRow({ error, ...control }: FieldRowProps) {
  const { field, labelId } = control
  return (
    <div className="rq-field">
      <span className="rq-field-label" id={labelId}>
        {field.label}
        {field.required && <i aria-hidden="true">*</i>}
      </span>
      <div className="rq-field-control">
        <FieldControl {...control} invalid={error !== ''} />
        <FieldNote error={error} description={field.description} />
      </div>
    </div>
  )
}

export function ChoiceForm({
  fields,
  values,
  shown,
  busy,
  onChange,
  onLeave,
}: {
  fields: FormField[]
  values: FormValues
  shown: ReadonlySet<string>
  busy: boolean
  onChange: (key: string, value: string | boolean) => void
  onLeave: (key: string) => void
}) {
  const scope = useId()
  return (
    <div className="rq-form" data-testid="agent-choice-form">
      {fields.map((field) => (
        <FieldRow
          key={field.key}
          field={field}
          labelId={`${scope}-${field.key}`}
          value={values[field.key]}
          error={shown.has(field.key) ? shortFieldError(field, values[field.key]) : ''}
          busy={busy}
          onChange={(value) => onChange(field.key, value)}
          onLeave={() => onLeave(field.key)}
        />
      ))}
    </div>
  )
}
