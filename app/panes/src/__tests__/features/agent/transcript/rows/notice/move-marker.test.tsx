import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { MoveBody } from '@/features/agent/api/chat/move-body'
import * as chatCommands from '@/features/agent/api/chat/agent-chat-commands'
import { MoveMarker, moveLabel } from '@/features/agent/transcript/rows/notice/move-marker'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'

const failed: MoveBody = {
  phase: 'failed',
  requestId: 'm1',
  to: 'ws-b',
  parentId: 'folder-b',
  label: 'feature-b',
  reason: 'gone',
}

describe('the move marker', () => {
  beforeEach(() => resetChatStore())

  it.each<[MoveBody, string]>([
    [{ ...failed, phase: 'requested' }, 'Moving to feature-b after this turn'],
    [{ ...failed, phase: 'done', toDir: '/b' }, 'Moved to feature-b — now working in /b'],
    [failed, 'Move to feature-b failed: gone'],
    [{ ...failed, phase: 'cancelled' }, 'Move cancelled'],
    [{ phase: 'requested', requestId: 'm1' }, 'Moving to another folder after this turn'],
    [{ phase: 'done', requestId: 'm1' }, 'Moved to another folder'],
    [{ phase: 'failed', requestId: 'm1' }, 'Move to another folder failed'],
  ])('words %o as %s', (move, text) => {
    expect(moveLabel(move)).toBe(text)
  })

  it.each<[string, MoveBody, boolean]>([
    ['a failed move that named a target', failed, true],
    ['a move still waiting', { ...failed, phase: 'requested' }, false],
    ['a failed move that named only its parent', { ...failed, to: undefined }, true],
    [
      "a failed move to the Space's top level",
      { ...failed, to: undefined, parentId: undefined },
      true,
    ],
  ])('offers Retry for %s: %s', (_name, move, offered) => {
    writeChat({ id: 'chat-1', workspaceId: 'ws-a' })
    render(<MoveMarker chatId="chat-1" move={move} />)
    expect(!!screen.queryByRole('button', { name: 'Retry' })).toBe(offered)
  })

  it("sends a top level move again to the Space's top level", () => {
    const place = vi.spyOn(chatCommands, 'setChatPlacement').mockResolvedValue({ id: 'chat-1' })
    writeChat({ id: 'chat-1', workspaceId: 'ws-a' })
    render(<MoveMarker chatId="chat-1" move={{ phase: 'failed', requestId: 'm1', order: 2 }} />)
    fireEvent.click(screen.getByRole('button', { name: 'Retry' }))
    expect(place).toHaveBeenCalledWith('chat-1', 'chat-1', {
      parentId: '',
      index: 2,
      requestId: expect.any(String),
    })
  })

  it('sends the move again where its request named', () => {
    const place = vi.spyOn(chatCommands, 'setChatPlacement').mockResolvedValue({ id: 'chat-1' })
    writeChat({ id: 'chat-1', workspaceId: 'ws-a' })
    render(<MoveMarker chatId="chat-1" move={failed} />)
    fireEvent.click(screen.getByRole('button', { name: 'Retry' }))
    expect(place).toHaveBeenCalledWith('chat-1', 'chat-1', {
      parentId: 'folder-b',
      index: 0,
      requestId: expect.any(String),
    })
  })
})
