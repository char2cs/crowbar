import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { EmojiPlugin, useEmojiDropdownMenuState } from '@platejs/emoji/react'
import { createPlateEditor, Plate } from 'platejs/react'
import { TooltipProvider } from '@/components/ui/tooltip-provider'
import { EmojiPicker } from '@/components/ui/emoji-picker'

const EMPTY_DOC = [{ type: 'p', children: [{ text: '' }] }]

function Harness({ onSelect }: { onSelect: (native: string) => void }) {
  const { emojiPickerState, isOpen, setIsOpen } = useEmojiDropdownMenuState({
    closeOnSelect: false,
  })

  const select = (emoji: Parameters<typeof emojiPickerState.onSelectEmoji>[0]) => {
    onSelect(emoji.skins[0].native)
    emojiPickerState.onSelectEmoji(emoji)
  }

  return (
    <EmojiPicker
      {...emojiPickerState}
      isOpen={isOpen}
      setIsOpen={setIsOpen}
      onSelectEmoji={select}
    />
  )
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

describe('EmojiPicker', () => {
  it('opens on the pick prompt with the search box focused', () => {
    renderPicker()

    expect(screen.getByLabelText('Search')).toHaveFocus()
    expect(screen.getByText('Pick an emoji...')).toBeInTheDocument()
  })

  it('offers a navigation button for each category the library holds', () => {
    renderPicker()

    expect(screen.getByRole('button', { name: 'Smileys & People' })).toBeInTheDocument()
  })

  it('clears a search with the clear button', () => {
    renderPicker()
    type('smile')
    expect(screen.getByLabelText('Search')).toHaveValue('smile')

    fireEvent.click(screen.getByRole('button', { name: 'Clear' }))

    expect(screen.getByLabelText('Search')).toHaveValue('')
  })

  it('says so when a search finds nothing', () => {
    renderPicker()
    type('zzzzqqqq')

    expect(screen.getByText('😢')).toBeInTheDocument()
  })
})
