import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'
import { ChatColumn } from '@/features/agent/chat/chat-column'
import { CHAT_VIEW } from '@/features/agent/pane/state/pane-views'

afterEach(() => void vi.restoreAllMocks())

describe('ChatColumn', () => {
  it.each([
    ['phone', 'true'],
    ['computer', null],
  ] as const)('holds the chat, marked for fingers on a %s', (device, touch) => {
    setDevice(device)
    render(
      <ChatColumn view={{ presentation: CHAT_VIEW, splitting: false }}>
        <p>the chat</p>
      </ChatColumn>,
    )
    const column = screen.getByText('the chat').parentElement
    expect(column?.getAttribute('data-touch')).toBe(touch)
  })
})
