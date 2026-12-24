import { useState, type ChangeEvent, type KeyboardEvent } from 'react'
import { MenuSearch } from '@/components/ui/dropdown/menu-search'
import { isImeKey } from '@/lib/interaction/is-ime-key'
import type { SlotChoice } from '@/sdk/slot/slot-choice'
import { MenuRow } from '@/features/agent/controls/menu-row'
import { slotGlyphOf } from '@/features/agent/composer/slot/slot-icon'
import { cn } from '@/lib/styling/class-names'

function matching(choices: SlotChoice[], query: string): SlotChoice[] {
  const needle = query.trim().toLowerCase()
  return choices.filter((choice) => choice.label.toLowerCase().includes(needle))
}

function reveal(list: Element, at: number) {
  const row = list.querySelectorAll('[role="option"]:enabled')[at]
  row?.scrollIntoView?.({ block: 'nearest' })
}

const GLYPH_PX = 12

function glyphOf(name: string | undefined) {
  if (!name) return undefined
  const { Icon, tint } = slotGlyphOf(name)
  return <Icon size={GLYPH_PX} className={cn('shrink-0', tint)} />
}

function useHighlight(shown: SlotChoice[], pick: (choice: SlotChoice) => void) {
  const [highlight, setHighlight] = useState(0)
  const pickable = shown.filter((choice) => choice.enabled)
  const current = pickable[Math.min(highlight, pickable.length - 1)]
  const move = (step: number, list: Element) => {
    const next = Math.max(0, Math.min(highlight + step, pickable.length - 1))
    setHighlight(next)
    reveal(list, next)
  }
  const actions = new Map<string, (list: Element) => void>([
    ['ArrowDown', (list) => move(1, list)],
    ['ArrowUp', (list) => move(-1, list)],
    ['Enter', () => current && pick(current)],
  ])
  const onKeyDown = (event: KeyboardEvent) => {
    const action = isImeKey(event.nativeEvent) ? undefined : actions.get(event.key)
    if (!action) return
    event.preventDefault()
    action(event.currentTarget)
  }
  const point = (choice: SlotChoice) => setHighlight(pickable.indexOf(choice))
  return { current, point, restart: () => setHighlight(0), onKeyDown }
}

function Choice({
  choice,
  ticked,
  highlight,
  onPick,
}: {
  choice: SlotChoice
  ticked: boolean
  highlight: ReturnType<typeof useHighlight>
  onPick: (choice: SlotChoice) => void
}) {
  return (
    <li role="presentation">
      <MenuRow
        role="option"
        aria-selected={ticked}
        disabled={!choice.enabled}
        ticked={ticked}
        glyph={glyphOf(choice.icon)}
        highlighted={choice === highlight.current}
        onMouseEnter={() => highlight.point(choice)}
        onFocus={() => highlight.point(choice)}
        onClick={() => onPick(choice)}
      >
        {choice.label}
      </MenuRow>
    </li>
  )
}

function useSearch(choices: SlotChoice[], onPick: (choice: SlotChoice) => void) {
  const [query, setQuery] = useState('')
  const shown = matching(choices, query)
  const highlight = useHighlight(shown, onPick)
  const typeQuery = (event: ChangeEvent<HTMLInputElement>) => {
    setQuery(event.target.value)
    highlight.restart()
  }
  return { query, typeQuery, shown, highlight }
}

export function ChoiceList({
  label,
  choices,
  held,
  multiple,
  searched,
  onPick,
  focusOnShow,
}: {
  label: string
  choices: SlotChoice[]
  held: Set<string>
  multiple: boolean
  searched: boolean
  onPick: (choice: SlotChoice) => void
  focusOnShow: (node: HTMLElement | null) => void
}) {
  const { query, typeQuery, shown, highlight } = useSearch(choices, onPick)
  return (
    <div onKeyDown={highlight.onKeyDown}>
      {searched && (
        <MenuSearch
          ref={focusOnShow}
          aria-label={`Search ${label}`}
          placeholder="Search"
          value={query}
          onChange={typeQuery}
          size="sm"
        />
      )}
      <ul
        ref={searched ? undefined : focusOnShow}
        tabIndex={-1}
        role="listbox"
        aria-label="Options"
        aria-multiselectable={multiple}
        className="max-h-60 overflow-y-auto p-1 outline-none"
      >
        {shown.map((choice) => (
          <Choice
            key={choice.value}
            choice={choice}
            ticked={held.has(choice.value)}
            highlight={highlight}
            onPick={onPick}
          />
        ))}
      </ul>
    </div>
  )
}
