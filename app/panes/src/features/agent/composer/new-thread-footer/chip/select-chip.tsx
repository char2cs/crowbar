import {
  useCallback,
  useRef,
  useState,
  type MouseEvent,
  type ReactNode,
  type RefObject,
} from 'react'
import { Dropdown } from '@/components/ui/dropdown/dropdown'
import { report, UNREACHED } from '@/lib/errors/report'
import type { SlotChoice } from '@/sdk/slot/slot-choice'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotOptionsSource } from '@/sdk/slot/field/slot-options-source'
import type { WishNote } from '@/sdk/wish/part/wish-note'
import { useShellDraws } from '@/lib/shell/sheet/shell-sheets'
import { UpDownIcon } from '@/features/agent/agent-icons'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import type { ChoiceEnd } from '@/features/agent/composer/new-thread-footer/choice-end'
import type { ClaimOpen } from '@/features/agent/composer/new-thread-footer/chip/claim-open'
import { PlacesSheet } from '@/features/agent/composer/new-thread-footer/chip/places-sheet'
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
  onDone: (value: FieldValue, end: ChoiceEnd) => void
}

const SINGLE = 'single'
const MULTIPLE = 'multiple'
const LOADING = 'loading'
const FROM_ACTION = 'fromAction'
const FAILED = 'failed'
const LOADING_TEXT = 'Loading…'
const FAILED_TEXT = 'Could not load options'
const NONE_TEXT = 'Nothing here can be picked.'
const RETRY_TEXT = 'Try again'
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

function noteOf({ field, source }: SelectChipProps, loaded: Loaded): WishNote | undefined {
  if (loaded === LOADING) return { text: field.placeholder ?? LOADING_TEXT, busy: true }
  const retry = source.kind === FROM_ACTION ? RETRY_TEXT : undefined
  if (loaded === FAILED) return { text: FAILED_TEXT, retry }
  if (loaded.some(({ enabled }) => enabled)) return undefined
  const words = loaded.flatMap(({ value, label }) => (value === '' ? [label] : []))
  return { text: words.join('\n') || NONE_TEXT, retry }
}

function failedWith(set: (loaded: Loaded) => void) {
  return (err: unknown) => {
    report(err, { action: FAILED_TEXT, fallback: UNREACHED })
    set(FAILED)
  }
}

function useChoices({ source, extensionId, target }: SelectChipProps) {
  const [fetched, setFetched] = useState<Loaded>(LOADING)
  const refresh = () => {
    if (source.kind !== FROM_ACTION) return
    setFetched(LOADING)
    const asked = loadChoices({ extensionId, action: source.value, ...target })
    asked.then(setFetched, failedWith(setFetched))
  }
  return { loaded: source.kind === 'fixed' ? source.value : fetched, refresh }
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
      searched={props.source.kind === FROM_ACTION || loaded.length > UNSEARCHED_CHOICES}
      onPick={onPick}
      focusOnShow={focusOnShow}
    />
  )
}

function spoken(label: string, shown: string): string {
  return shown === label ? label : `${label}: ${shown}`
}

const keepFocus = (event: MouseEvent) => event.preventDefault()

function Trigger({
  anchorRef,
  props,
  open,
  known,
  isShellDrawn,
  onToggle,
}: {
  anchorRef: RefObject<HTMLButtonElement | null>
  props: SelectChipProps
  open: boolean
  known: SlotChoice[]
  isShellDrawn: boolean
  onToggle: () => void
}) {
  const shown = summary(props, known)
  return (
    <button
      ref={anchorRef}
      type="button"
      className="chip inline-flex min-w-0 max-w-full items-center gap-1 rounded-md outline-hidden ring-ring/24 focus-visible:ring-[3px] focus-visible:ring-inset"
      aria-label={isShellDrawn ? spoken(props.field.label, shown) : props.field.label}
      aria-haspopup={isShellDrawn ? undefined : 'menu'}
      aria-expanded={open}
      onMouseDown={isShellDrawn ? keepFocus : undefined}
      onClick={onToggle}
    >
      <span className="truncate">{shown}</span>
      <UpDownIcon size={CARET_PX} className="shrink-0 opacity-55" />
    </button>
  )
}

function useListOpen(props: SelectChipProps) {
  const { loaded, refresh } = useChoices(props)
  const [open, setOpen] = useState(false)
  const { show, cancel, listenForTyping, noteTyping } = useFocusOnShow()
  const openNow = () => {
    refresh()
    setOpen(true)
  }
  const answered = useOpensItself(props.claimOpen, (claim) => {
    listenForTyping()
    if (claim.typed) noteTyping()
    openNow()
  })
  const close = useCallback(() => {
    answered()
    cancel()
    setOpen(false)
  }, [answered, cancel])
  const leave = () => {
    close()
    props.onDone(props.value, 'dismissed')
  }
  return { loaded, refresh, open, show, close, leave, openNow }
}

interface ListMenuProps {
  props: SelectChipProps
  open: boolean
  anchorRef: RefObject<HTMLButtonElement | null>
  close: () => void
  children: ReactNode
}

function ListMenu({ props, open, anchorRef, close, children }: ListMenuProps) {
  return (
    <Dropdown
      isOpen={open}
      onClose={close}
      onEscape={() => props.onDone(props.value, 'dismissed')}
      anchorRef={anchorRef}
      anchorSide="top"
      anchorAlign="start"
      className="chat-menu"
      style={{ width: MENU_WIDTH_PX }}
    >
      {children}
    </Dropdown>
  )
}

export function SelectChip(props: SelectChipProps) {
  const anchorRef = useRef<HTMLButtonElement>(null)
  const { loaded, refresh, open, show, close, leave, openNow } = useListOpen(props)
  const pick = (choice: SlotChoice) => {
    const value = picked(props, choice)
    props.onChange(value)
    if (props.selection !== SINGLE) return
    close()
    props.onDone(value, 'picked')
  }
  const isShellDrawn = useShellDraws('places')
  const known = Array.isArray(loaded) ? loaded : []
  return (
    <>
      <Trigger
        anchorRef={anchorRef}
        props={props}
        open={open}
        known={known}
        isShellDrawn={isShellDrawn}
        onToggle={open ? close : openNow}
      />
      {isShellDrawn && open && (
        <PlacesSheet
          title={props.field.label}
          choices={known}
          chosen={chosenOf(props.value)}
          selection={props.selection}
          note={noteOf(props, loaded)}
          onPick={pick}
          onLeave={leave}
          onRetry={refresh}
        />
      )}
      <ListMenu props={props} open={open && !isShellDrawn} anchorRef={anchorRef} close={close}>
        <Panel props={props} loaded={loaded} onPick={pick} focusOnShow={show} />
      </ListMenu>
    </>
  )
}
