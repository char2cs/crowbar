import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { MobileChatList } from '@/features/window/components/mobile/tree/mobile-chat-list'
import type { NativeSidebar } from '@/features/window/native-chrome/screen/native-sidebar'

const snapshot: NativeSidebar = {
  focusedChatId: null,
  activeProjectId: 'p1',
  projects: [],
  hosts: [],
  rows: [
    {
      id: 'c',
      kind: 'chat',
      label: 'Fix pricing',
      parentId: null,
      order: 0,
      workspaceId: 'ws-1',
      working: false,
      hasView: false,
    },
  ],
  active: [],
  collapsed: [],
  actions: {},
  drop: null,
  readout: null,
}

describe('MobileChatList', () => {
  it('asks to open the chat that was chosen', () => {
    const send = vi.fn()
    render(<MobileChatList snapshot={snapshot} send={send} />)
    fireEvent.click(screen.getByText('Fix pricing'))
    expect(send).toHaveBeenCalledWith({ type: 'selectRow', id: 'c' })
  })

  it.each([
    ['New thread', 'newThread'],
    ['Settings', 'openSettings'],
  ])('offers %s', (name, type) => {
    const send = vi.fn()
    render(<MobileChatList snapshot={snapshot} send={send} />)
    fireEvent.click(screen.getByRole('button', { name }))
    expect(send).toHaveBeenCalledWith({ type })
  })
})
