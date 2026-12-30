import { slotGlyphOf } from '@/features/agent/composer/slot/slot-icon'
import { useShellSheet } from '@/lib/shell/sheet/use-shell-sheet'
import type { SlotChoice } from '@/sdk/slot/slot-choice'
import type { WishAnswer } from '@/sdk/wish/answer/wish-answer'
import type { WishChoice } from '@/sdk/wish/part/wish-choice'

const TICK = 'Check'

interface PlacesSheetProps {
  title: string
  choices: SlotChoice[]
  chosen: string[]
  selection: 'single' | 'multiple'
  onPick: (choice: SlotChoice) => void
  onLeave: () => void
}

function placeOf({ value, label, icon }: SlotChoice, ticked: Set<string>): WishChoice {
  const name = ticked.has(value) ? TICK : icon && slotGlyphOf(icon).native
  return { id: value, title: label, icon: name ? { kind: 'symbol', name } : undefined }
}

export function PlacesSheet(props: PlacesSheetProps) {
  const { title, choices, chosen, selection, onPick, onLeave } = props
  const ticked = new Set(selection === 'multiple' ? chosen : [])
  const offered = choices.filter(({ enabled }) => enabled)
  const onAnswer = (answer: WishAnswer) => {
    if (answer.kind === 'closed') return onLeave()
    const choice = offered.find(
      ({ value }) => answer.kind === 'pickPlace' && value === answer.place,
    )
    if (choice) onPick(choice)
  }
  const places = offered.map((choice) => placeOf(choice, ticked))
  const only = selection === 'single' ? chosen[0] : undefined
  useShellSheet({ kind: 'places', title, places, chosen: only }, onAnswer)
  return null
}
