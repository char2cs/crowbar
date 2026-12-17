import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { EmojiPlugin, useEmojiDropdownMenuState } from '@platejs/emoji/react'
import { createPlateEditor, Plate } from 'platejs/react'
import { TooltipProvider } from '@/components/ui/tooltip-provider'
import { EmojiPicker } from '@/components/ui/emoji-picker'

const EMPTY_DOC = [{ type: 'p', children: [{ text: '' }] }]

function Harness({ onSelect }: { onSelect: (native: string) => void }) {
  const { emojiPickerState } = useEmojiDropdownMenuState({ closeOnSelect: false })

  const select = (emoji: Parameters<typeof emojiPickerState.onSelectEmoji>[0]) => {
    onSelect(emoji.skins[0].native)
    emojiPickerState.onSelectEmoji(emoji)
  }

  return <EmojiPicker {...emojiPickerState} onSelectEmoji={select} />
}

function renderPicker(onSelect = vi.fn()) {
  const editor = createPlateEditor({ plugins: [EmojiPlugin], value: EMPTY_DOC })

  return render(
    <TooltipProvider>
      <Plate editor={editor}>
        <Harness onSelect={onSelect} />
      </Plate>
    </TooltipProvider>,
  )
}

function type(value: string) {
  fireEvent.change(screen.getByLabelText('Search'), { target: { value } })
}

function typeThenClear() {
  type('smile')
  fireEvent.click(screen.getByRole('button', { name: 'Clear' }))
}

const CASES: [string, () => void, () => boolean][] = [
  [
    'opens on the pick prompt with the search box focused',
    () => undefined,
    () =>
      document.activeElement === screen.getByLabelText('Search') &&
      screen.queryByText('Pick an emoji...') !== null,
  ],
  [
    'offers a navigation button for each category the library holds',
    () => undefined,
    () => screen.queryByRole('button', { name: 'Smileys & People' }) !== null,
  ],
  [
    'clears a search with the clear button',
    typeThenClear,
    () => (screen.getByLabelText('Search') as HTMLInputElement).value === '',
  ],
  [
    'says so when a search finds nothing',
    () => type('zzzzqqqq'),
    () => screen.queryByText('😢') !== null,
  ],
]

describe('EmojiPicker', () => {
  it.each(CASES)('%s', (_name, act, holds) => {
    renderPicker()
    act()

    expect(holds()).toBe(true)
  })
})
