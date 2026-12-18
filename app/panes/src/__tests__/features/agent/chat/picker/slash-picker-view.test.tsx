import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { SlashPickerView } from '@/features/agent/chat/picker/slash-picker-view'
import type { ChatInput } from '@/features/agent/chat/draft/chat-input'
import type { ChatComposer } from '@/features/agent/chat/composer/chat-composer'

vi.mock('@/features/agent/composer/draft/stash/composer-slash-picker', () => ({
  ComposerSlashPicker: (p: { variant: string; total: number }) => (
    <div>{`${p.variant}:${p.total}`}</div>
  ),
}))

const composerOf = (mention: { open: boolean }) =>
  ({ mention, slash: { total: 7 } }) as unknown as ChatComposer

const inputOf = (state: { pickerOpen: boolean }) =>
  ({
    ...state,
    scope: undefined,
    picker: { items: [], selected: 0, query: '' },
    selectSlashItem: vi.fn(),
  }) as unknown as ChatInput

describe('SlashPickerView', () => {
  it.each([
    { pickerOpen: false, mentionOpen: false, shown: null },
    { pickerOpen: true, mentionOpen: true, shown: 'files:7' },
    { pickerOpen: true, mentionOpen: false, shown: 'commands:7' },
  ])(
    'open $pickerOpen, mention $mentionOpen shows $shown',
    ({ pickerOpen, mentionOpen, shown }) => {
      const { container } = render(
        <SlashPickerView
          composer={composerOf({ open: mentionOpen })}
          input={inputOf({ pickerOpen })}
        />,
      )
      if (shown === null) return expect(container).toBeEmptyDOMElement()
      expect(screen.getByText(shown)).toBeInTheDocument()
    },
  )
})
