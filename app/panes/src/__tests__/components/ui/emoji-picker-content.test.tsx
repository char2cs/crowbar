import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { EmojiPlugin, useEmojiDropdownMenuState } from '@platejs/emoji/react'
import { createPlateEditor, Plate } from 'platejs/react'
import { EmojiPickerContent } from '@/components/ui/emoji-picker-content'

function Harness({ onSelect }: { onSelect: (native: string) => void }) {
  const { emojiPickerState } = useEmojiDropdownMenuState({ closeOnSelect: false })

  return (
    <>
      <input
        aria-label="query"
        value={emojiPickerState.searchValue}
        onChange={(event) => emojiPickerState.setSearch(event.target.value)}
      />
      <EmojiPickerContent
        {...emojiPickerState}
        visibleCategories={new Map([['people', true]])}
        onSelectEmoji={(emoji) => onSelect(emoji.skins[0].native)}
      />
    </>
  )
}

function renderContent(onSelect = vi.fn()) {
  const editor = createPlateEditor({
    plugins: [EmojiPlugin],
    value: [{ type: 'p', children: [{ text: '' }] }],
  })

  return render(
    <Plate editor={editor}>
      <Harness onSelect={onSelect} />
    </Plate>,
  )
}

interface Rig {
  container: HTMLElement
  onSelect: ReturnType<typeof vi.fn>
}

function search(rig: Rig) {
  fireEvent.change(screen.getByLabelText('query'), { target: { value: 'grinning' } })
  return rig
}

function clickFirst(rig: Rig) {
  fireEvent.click(rig.container.querySelector('[data-id="people"] button') as HTMLButtonElement)
  return rig
}

function idle(rig: Rig) {
  return rig
}

function hasId(rig: Rig, id: string) {
  return rig.container.querySelector(`[data-id="${id}"]`) !== null
}

function pickedFirst(rig: Rig) {
  const first = rig.container.querySelector('[data-id="people"] button') as HTMLButtonElement
  return rig.onSelect.mock.calls.flat().join() === first.getAttribute('aria-label')
}

const CASES: [string, (rig: Rig) => Rig, (rig: Rig) => boolean][] = [
  [
    'lists the categories while nothing is searched',
    idle,
    (rig) => hasId(rig, 'people') && !hasId(rig, 'search'),
  ],
  [
    'swaps the categories for search results while searching',
    search,
    (rig) => hasId(rig, 'search') && !hasId(rig, 'people'),
  ],
  ['hands the chosen emoji of a visible category to onSelectEmoji', clickFirst, pickedFirst],
]

describe('EmojiPickerContent', () => {
  it.each(CASES)('%s', (_name, act, holds) => {
    const onSelect = vi.fn()
    const rig = act({ container: renderContent(onSelect).container, onSelect })

    expect(holds(rig)).toBe(true)
  })
})
