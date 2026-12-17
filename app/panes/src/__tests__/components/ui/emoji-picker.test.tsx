import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { EmojiPlugin, useEmojiDropdownMenuState } from '@platejs/emoji/react'
import { createPlateEditor, Plate } from 'platejs/react'
import { TooltipProvider } from '@/components/ui/tooltip-provider'
import { EmojiPicker } from '@/components/ui/emoji-picker'

function Harness({ onSelect }: { onSelect: (native: string) => void }) {
  const { emojiPickerState } = useEmojiDropdownMenuState({ closeOnSelect: false })

  return (
    <EmojiPicker
      {...emojiPickerState}
      onSelectEmoji={(emoji) => {
        onSelect(emoji.skins[0].native)
        emojiPickerState.onSelectEmoji(emoji)
      }}
    />
  )
}

function renderPicker(onSelect = vi.fn()) {
  const editor = createPlateEditor({
    plugins: [EmojiPlugin],
    value: [{ type: 'p', children: [{ text: '' }] }],
  })

  return render(
    <TooltipProvider>
      <Plate editor={editor}>
        <Harness onSelect={onSelect} />
      </Plate>
    </TooltipProvider>,
  )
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

    fireEvent.change(screen.getByLabelText('Search'), { target: { value: 'smile' } })
    expect(screen.getByLabelText('Search')).toHaveValue('smile')
    fireEvent.click(screen.getByRole('button', { name: 'Clear' }))

    expect(screen.getByLabelText('Search')).toHaveValue('')
  })

  it('says so when a search finds nothing', () => {
    renderPicker()

    fireEvent.change(screen.getByLabelText('Search'), { target: { value: 'zzzzqqqq' } })

    expect(screen.getByText('😢')).toBeInTheDocument()
  })
})
