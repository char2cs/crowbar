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

function firstPeopleButton(container: HTMLElement) {
  return container.querySelector('[data-id="people"] button') as HTMLButtonElement
}

describe('EmojiPickerContent', () => {
  it('lists the categories while nothing is searched', () => {
    const { container } = renderContent()

    expect(container.querySelector('[data-id="people"]')).not.toBeNull()
    expect(container.querySelector('[data-id="search"]')).toBeNull()
  })

  it('swaps the categories for search results while searching', () => {
    const { container } = renderContent()

    fireEvent.change(screen.getByLabelText('query'), { target: { value: 'grinning' } })

    expect(container.querySelector('[data-id="search"]')).not.toBeNull()
    expect(container.querySelector('[data-id="people"]')).toBeNull()
  })

  it('hands the chosen emoji of a visible category to onSelectEmoji', () => {
    const onSelect = vi.fn()
    const { container } = renderContent(onSelect)
    const first = firstPeopleButton(container)

    fireEvent.click(first)

    expect(onSelect).toHaveBeenCalledExactlyOnceWith(first.getAttribute('aria-label'))
  })
})
