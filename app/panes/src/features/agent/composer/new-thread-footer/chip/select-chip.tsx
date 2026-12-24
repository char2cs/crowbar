import { useCallback, useRef, useState, type KeyboardEvent, type RefObject } from 'react'
import { Dropdown } from '@/components/ui/dropdown/dropdown'
import { MenuSearch } from '@/components/ui/dropdown/menu-search'
import { report, UNREACHED } from '@/lib/errors/report'
import { isImeKey } from '@/lib/interaction/is-ime-key'
import type { SlotChoice } from '@/sdk/slot/slot-choice'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotOptionsSource } from '@/sdk/slot/field/slot-options-source'
import { UpDownIcon } from '@/features/agent/agent-icons'
import { MenuRow } from '@/features/agent/controls/menu-tick'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import { loadChoices } from '@/features/agent/composer/new-thread-footer/feed/load-choices'

type Loaded = SlotChoice[] | 'loading' | 'failed'
type FocusRef = ReturnType<typeof useFocusOnShow>['show']

interface SelectChipProps {
  extensionId: string
  field: SlotField
  source: SlotOptionsSource
  selection: 'single' | 'multiple'
  value: FieldValue
  target: { spaceId: string; folderId: string }
  onChange: (value: FieldValue) => void
}

const LOADING = 'loading'
const FAILED = 'failed'
const LOADING_TEXT = 'Loading…'
const FAILED_TEXT = 'Could not load options'
const UNSEARCHED_CHOICES = 7
const MENU_WIDTH_PX = 280
const CARET_PX = 12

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

function useFocusOnShow() {
  const frame = useRef(0)
  const cancel = useCallback(() => window.cancelAnimationFrame(frame.current), [])
  const show = useCallback(
    (node: HTMLElement | null) => {
      if (!node) return
      frame.current = window.requestAnimationFrame(() => node.focus())
      return cancel
    },
    [cancel],
  )
  return { show, cancel }
}

function useHighlight(shown: SlotChoice[], pick: (choice: SlotChoice) => void) {
  const [highlight, setHighlight] = useState(0)
  const pickable = shown.filter((choice) => choice.enabled)
  const current = pickable[Math.min(highlight, pickable.length - 1)]
  const move = (step: number) =>
    setHighlight(Math.max(0, Math.min(highlight + step, pickable.length - 1)))
  const actions = new Map<string, () => void>([
    ['ArrowDown', () => move(1)],
    ['ArrowUp', () => move(-1)],
    ['Enter', () => current && pick(current)],
  ])
  const onKeyDown = (event: KeyboardEvent) => {
    const action = isImeKey(event.nativeEvent) ? undefined : actions.get(event.key)
    if (!action) return
    event.preventDefault()
    action()
  }
  const point = (choice: SlotChoice) => setHighlight(pickable.indexOf(choice))
  return { current, point, restart: () => setHighlight(0), onKeyDown }
}

function Choices({
  props,
  choices,
  onPick,
  focusOnShow,
}: {
  props: SelectChipProps
  choices: SlotChoice[]
  onPick: (choice: SlotChoice) => void
  focusOnShow: FocusRef
}) {
  const [query, setQuery] = useState('')
  const shown = matching(choices, query)
  const highlight = useHighlight(shown, onPick)
  const searched = props.source.kind === 'fromAction' || choices.length > UNSEARCHED_CHOICES
  const held = new Set(chosenOf(props.value))
  return (
    <div onKeyDown={highlight.onKeyDown}>
      {searched && (
        <MenuSearch
          ref={focusOnShow}
          aria-label={`Search ${props.field.label}`}
          placeholder="Search"
          value={query}
          onChange={(event) => {
            setQuery(event.target.value)
            highlight.restart()
          }}
          size="sm"
        />
      )}
      <ul
        ref={searched ? undefined : focusOnShow}
        tabIndex={-1}
        role="listbox"
        aria-label="Options"
        aria-multiselectable={props.selection === 'multiple'}
        className="max-h-60 overflow-y-auto p-1 outline-none"
      >
        {shown.map((choice) => (
          <li key={choice.value} role="presentation">
            <MenuRow
              role="option"
              aria-selected={held.has(choice.value)}
              disabled={!choice.enabled}
              ticked={held.has(choice.value)}
              highlighted={choice === highlight.current}
              onMouseEnter={() => highlight.point(choice)}
              onFocus={() => highlight.point(choice)}
              onClick={() => onPick(choice)}
            >
              {choice.label}
            </MenuRow>
          </li>
        ))}
      </ul>
    </div>
  )
}

function Panel({
  props,
  loaded,
  onPick,
  focusOnShow,
}: {
  props: SelectChipProps
  loaded: Loaded
  onPick: (choice: SlotChoice) => void
  focusOnShow: FocusRef
}) {
  if (loaded === LOADING)
    return <p className="px-2 py-1">{props.field.placeholder ?? LOADING_TEXT}</p>
  if (loaded === FAILED) return <p className="px-2 py-1">{FAILED_TEXT}</p>
  return <Choices props={props} choices={loaded} onPick={onPick} focusOnShow={focusOnShow} />
}

function Trigger({
  anchorRef,
  props,
  open,
  known,
  onToggle,
}: {
  anchorRef: RefObject<HTMLButtonElement | null>
  props: SelectChipProps
  open: boolean
  known: SlotChoice[]
  onToggle: () => void
}) {
  return (
    <button
      ref={anchorRef}
      type="button"
      className="chip inline-flex items-center gap-1"
      aria-label={props.field.label}
      aria-haspopup="menu"
      aria-expanded={open}
      onClick={onToggle}
    >
      {summary(chosenOf(props.value), known, props.field)}
      <UpDownIcon size={CARET_PX} className="shrink-0 opacity-55" />
    </button>
  )
}

export function SelectChip(props: SelectChipProps) {
  const { loaded, refresh } = useChoices(props)
  const [open, setOpen] = useState(false)
  const anchorRef = useRef<HTMLButtonElement>(null)
  const { show, cancel } = useFocusOnShow()
  const close = useCallback(() => {
    cancel()
    setOpen(false)
  }, [cancel])
  const toggle = () => {
    if (open) return close()
    refresh()
    setOpen(true)
  }
  const pick = (choice: SlotChoice) => {
    props.onChange(picked(props, choice))
    if (props.selection !== 'single') return
    close()
    anchorRef.current?.focus()
  }
  return (
    <>
      <Trigger
        anchorRef={anchorRef}
        props={props}
        open={open}
        known={Array.isArray(loaded) ? loaded : []}
        onToggle={toggle}
      />
      <Dropdown
        isOpen={open}
        onClose={close}
        anchorRef={anchorRef}
        anchorSide="top"
        anchorAlign="start"
        className="chat-menu"
        style={{ width: MENU_WIDTH_PX }}
      >
        <Panel props={props} loaded={loaded} onPick={pick} focusOnShow={show} />
      </Dropdown>
    </>
  )
}
