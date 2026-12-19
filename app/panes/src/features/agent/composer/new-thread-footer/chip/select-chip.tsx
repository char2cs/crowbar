import { useState } from 'react'
import { Popover, PopoverContent } from '@/components/ui/popover/popover'
import { PopoverTrigger } from '@/components/ui/popover/popover-trigger'
import { report, UNREACHED } from '@/lib/errors/report'
<<<<<<< HEAD:app/panes/src/features/agent/composer/new-thread-footer/select-chip.tsx
import type { SlotChoice } from '@/sdk/slot/composer/slot-choice'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotOptionsSource } from '@/sdk/slot/field/slot-options-source'
import type { FieldValue } from './field-value'
import { loadChoices } from './load-choices'
=======
import type { SlotChoice } from '@/sdk/slot/composer/slot-choice'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotOptionsSource } from '@/sdk/slot/field/slot-options-source'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import { loadChoices } from '@/features/agent/composer/new-thread-footer/feed/load-choices'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/new-thread-footer/chip/select-chip.tsx

type Loaded = SlotChoice[] | 'loading' | 'failed'

interface SelectChipProps {
  extensionId: string
  field: SlotField
  source: SlotOptionsSource
  selection: 'single' | 'multiple'
  value: FieldValue
  target: { spaceId: string; folderId: string }
  onChange: (value: FieldValue) => void
}

interface OptionsProps {
  choices: SlotChoice[]
  chosen: string[]
  query: string
  onPick: (choice: SlotChoice) => void
}

const LOADING = 'loading'
const FAILED = 'failed'
const LOADING_TEXT = 'Loading…'
const FAILED_TEXT = 'Could not load options'

function chosenOf(value: FieldValue): string[] {
  if (Array.isArray(value)) return value
  return value === '' || typeof value === 'boolean' ? [] : [value]
}

function summary(chosen: string[], choices: SlotChoice[], field: SlotField): string {
  if (chosen.length === 0) return field.placeholder ?? field.label
  const names = chosen.map((value) => choices.find((c) => c.value === value)?.label ?? value)
  return names.join(', ')
}

function matching(choices: SlotChoice[], query: string): SlotChoice[] {
  const needle = query.trim().toLowerCase()
  return choices.filter((choice) => choice.label.toLowerCase().includes(needle))
}

function toggled(chosen: string[], value: string): string[] {
  return chosen.includes(value) ? chosen.filter((held) => held !== value) : [...chosen, value]
}

function picked(props: SelectChipProps, choice: SlotChoice): FieldValue {
  if (props.selection === 'single') return choice.value
  return toggled(chosenOf(props.value), choice.value)
}

function failedWith(set: (loaded: Loaded) => void) {
  return (err: unknown) => {
    report(err, { action: FAILED_TEXT, fallback: UNREACHED })
    set(FAILED)
  }
}

function useChoices({ source, extensionId, target }: SelectChipProps) {
  const [loaded, setLoaded] = useState<Loaded>(source.kind === 'fixed' ? source.value : LOADING)
  const refresh = () => {
    if (source.kind !== 'fromAction') return
    setLoaded(LOADING)
    const asked = loadChoices({ extensionId, action: source.value, ...target })
    asked.then(setLoaded, failedWith(setLoaded))
  }
  return { loaded, refresh }
}

function Options({ choices, chosen, query, onPick }: OptionsProps) {
  const held = new Set(chosen)
  return (
    <ul role="listbox" aria-label="Options" className="max-h-60 overflow-y-auto">
      {matching(choices, query).map((choice) => (
        <li key={choice.value} role="presentation">
          <button
            type="button"
            role="option"
            aria-selected={held.has(choice.value)}
            disabled={!choice.enabled}
            className="w-full rounded px-2 py-1 text-left hover:bg-muted disabled:opacity-50"
            onClick={() => onPick(choice)}
          >
            {choice.label}
          </button>
        </li>
      ))}
    </ul>
  )
}

function Panel({ props, loaded }: { props: SelectChipProps; loaded: Loaded }) {
  const [query, setQuery] = useState('')
  if (loaded === LOADING)
    return <p className="px-2 py-1">{props.field.placeholder ?? LOADING_TEXT}</p>
  if (loaded === FAILED) return <p className="px-2 py-1">{FAILED_TEXT}</p>
  return (
    <div className="flex w-56 flex-col gap-1">
      <input
        aria-label={`Search ${props.field.label}`}
        className="rounded border px-2 py-1"
        value={query}
        onChange={(event) => setQuery(event.target.value)}
      />
      <Options
        choices={loaded}
        chosen={chosenOf(props.value)}
        query={query}
        onPick={(choice) => props.onChange(picked(props, choice))}
      />
    </div>
  )
}

export function SelectChip(props: SelectChipProps) {
  const { loaded, refresh } = useChoices(props)
  const known = Array.isArray(loaded) ? loaded : []
  return (
    <Popover onOpenChange={(open) => open && refresh()}>
      <PopoverTrigger className="chip inline-flex items-center" aria-label={props.field.label}>
        {summary(chosenOf(props.value), known, props.field)}
      </PopoverTrigger>
      <PopoverContent side="top" align="start" className="p-2">
        <Panel props={props} loaded={loaded} />
      </PopoverContent>
    </Popover>
  )
}
