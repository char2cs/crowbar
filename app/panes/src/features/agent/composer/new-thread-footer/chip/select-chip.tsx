import { useCallback, useRef, useState, type RefObject } from 'react'
import { flushSync } from 'react-dom'
import { Dropdown } from '@/components/ui/dropdown/dropdown'
import { report, UNREACHED } from '@/lib/errors/report'
import type { SlotChoice } from '@/sdk/slot/slot-choice'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotOptionsSource } from '@/sdk/slot/field/slot-options-source'
import { UpDownIcon } from '@/features/agent/agent-icons'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import type { ClaimOpen } from '@/features/agent/composer/new-thread-footer/chip/claim-open'
import { ChoiceList } from '@/features/agent/composer/new-thread-footer/chip/choice-list'
import {
  useFocusOnShow,
  useOpensItself,
} from '@/features/agent/composer/new-thread-footer/chip/use-list-focus'
import { loadChoices } from '@/features/agent/composer/new-thread-footer/feed/load-choices'

type Loaded = SlotChoice[] | 'loading' | 'failed'
type FocusRef = ReturnType<typeof useFocusOnShow>['show']

interface SelectChipProps {
  extensionId: string
  field: SlotField
  source: SlotOptionsSource
  selection: typeof SINGLE | typeof MULTIPLE
  value: FieldValue
  target: { spaceId: string; folderId: string }
  onChange: (value: FieldValue) => void
  claimOpen?: ClaimOpen
  onDone: (value: FieldValue) => void
}

const SINGLE = 'single'
const MULTIPLE = 'multiple'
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

function unchosen({ field, source }: SelectChipProps): string {
  return source.kind === 'fixed' ? (field.placeholder ?? field.label) : field.label
}

function summary(props: SelectChipProps, choices: SlotChoice[]): string {
  const chosen = chosenOf(props.value)
  if (chosen.length === 0) return unchosen(props)
  const names = chosen.map((value) => choices.find((c) => c.value === value)?.label ?? value)
  return names.join(', ')
}

function toggled(chosen: string[], value: string): string[] {
  return chosen.includes(value) ? chosen.filter((held) => held !== value) : [...chosen, value]
}

function picked(props: SelectChipProps, choice: SlotChoice): FieldValue {
  if (props.selection === SINGLE) return choice.value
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

function Notice({ children }: { children: string }) {
  return <p className="ui-font ui-text-sm px-3.5 py-2.5 text-foreground">{children}</p>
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
  if (loaded === LOADING) return <Notice>{props.field.placeholder ?? LOADING_TEXT}</Notice>
  if (loaded === FAILED) return <Notice>{FAILED_TEXT}</Notice>
  return (
    <ChoiceList
      label={props.field.label}
      choices={loaded}
      held={new Set(chosenOf(props.value))}
      multiple={props.selection === MULTIPLE}
      searched={props.source.kind === 'fromAction' || loaded.length > UNSEARCHED_CHOICES}
      onPick={onPick}
      focusOnShow={focusOnShow}
    />
  )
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
      className="chip inline-flex min-w-0 max-w-full items-center gap-1 rounded-md outline-hidden ring-ring/24 focus-visible:ring-[3px] focus-visible:ring-inset"
      aria-label={props.field.label}
      aria-haspopup="menu"
      aria-expanded={open}
      onClick={onToggle}
    >
      <span className="truncate">{summary(props, known)}</span>
      <UpDownIcon size={CARET_PX} className="shrink-0 opacity-55" />
    </button>
  )
}

function useListOpen(props: SelectChipProps) {
  const { loaded, refresh } = useChoices(props)
  const [open, setOpen] = useState(false)
  const { show, cancel, listenForTyping, noteTyping } = useFocusOnShow()
  const close = useCallback(() => {
    cancel()
    setOpen(false)
  }, [cancel])
  const openNow = () => {
    refresh()
    setOpen(true)
  }
  useOpensItself(props.claimOpen, (claim) => {
    listenForTyping()
    if (claim.typed) noteTyping()
    openNow()
  })
  return { loaded, open, show, close, openNow }
}

function pickOne(props: SelectChipProps, value: FieldValue, close: () => void): void {
  flushSync(() => {
    props.onChange(value)
    close()
  })
  props.onDone(value)
}

export function SelectChip(props: SelectChipProps) {
  const anchorRef = useRef<HTMLButtonElement>(null)
  const { loaded, open, show, close, openNow } = useListOpen(props)
  const pick = (choice: SlotChoice) => {
    const value = picked(props, choice)
    if (props.selection !== SINGLE) return props.onChange(value)
    pickOne(props, value, close)
  }
  return (
    <>
      <Trigger
        anchorRef={anchorRef}
        props={props}
        open={open}
        known={Array.isArray(loaded) ? loaded : []}
        onToggle={open ? close : openNow}
      />
      <Dropdown
        isOpen={open}
        onClose={close}
        onEscape={() => props.onDone(props.value)}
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
