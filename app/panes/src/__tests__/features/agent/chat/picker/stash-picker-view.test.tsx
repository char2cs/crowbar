import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { StashPickerView } from '@/features/agent/chat/picker/stash-picker-view'
import type { ChatComposer } from '@/features/agent/chat/send/chat-composer'

const composerOf = (over: Record<string, unknown>) =>
  ({
    stashPickerOpen: true,
    stashes: [{ id: 's1', markdown: 'Fix the bug', createdAt: '2026-01-01T00:00:00Z' }],
    restoreStash: vi.fn(),
    closeStashPicker: vi.fn(),
    editorRef: { current: null },
    ...over,
  }) as unknown as ChatComposer

describe('StashPickerView', () => {
  it('renders nothing while the picker is closed', () => {
    const { container } = render(
      <StashPickerView composer={composerOf({ stashPickerOpen: false })} />,
    )
    expect(container).toBeEmptyDOMElement()
  })

  it('restores the chosen stash', () => {
    const restoreStash = vi.fn()
    render(<StashPickerView composer={composerOf({ restoreStash })} />)
    fireEvent.click(screen.getByText('Fix the bug'))
    expect(restoreStash).toHaveBeenCalledWith(expect.objectContaining({ id: 's1' }))
  })
})
