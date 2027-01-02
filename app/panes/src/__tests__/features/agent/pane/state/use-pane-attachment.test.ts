import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import * as commandsApi from '@/features/agent/api/chat/agent-chat-commands'
import { usePaneAttachment } from '@/features/agent/pane/state/use-pane-attachment'
import { resetChatStore, seedChats } from '@/__tests__/__fixtures__/chat/agent-chat'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { putEntities, resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import { destroyHostRuntime, getOrCreateHostRuntime } from '@/features/hosts/host-runtime-registry'
import { useConnectionStore } from '@/lib/ws/connection/connection-store'

function attachmentOn(
  chatId: string,
  {
    providerName = 'Provider A',
    presentation = 'terminal',
    hostId = 'local',
  }: { providerName?: string; presentation?: 'chat' | 'terminal'; hostId?: string } = {},
) {
  return renderHook(() =>
    usePaneAttachment({
      wsId: 'w1',
      hostId,
      chatId,
      providerName,
      presentation,
      promptReplacing: false,
    }),
  ).result
}

describe('usePaneAttachment', () => {
  afterEach(() => {
    resetChatStore()
    vi.restoreAllMocks()
  })

  it('reads a new chat no CLI has run on as idle, with nothing to say', () => {
    seedChats([{ id: 'c1' }])
    seedFeed('c1')

    const result = attachmentOn('c1')

    expect(result.current.attachment).toEqual({ state: 'idle' })
    expect(result.current.canSend).toBe(true)
  })

  it('starts a new chat through the same resume a dormant one takes', () => {
    const resume = vi.spyOn(commandsApi, 'resumeChat').mockResolvedValue('r1')
    seedChats([{ id: 'c1' }])
    seedFeed('c1')

    attachmentOn('c1').current.startSession()

    expect(resume).toHaveBeenCalledWith('w1', 'c1')
  })

  it.each(['stopped', 'exited', 'daemon_restart', 'connection_lost'])(
    'has no sentence for an exit by %s: the next message continues the chat',
    (reason) => {
      const l = ledger('c1')
      seedChats([{ id: 'c1' }])
      seedFeed('c1', [l.row('runner_exited', { runnerId: 'r1', reason, exitCode: 0 })])

      expect(attachmentOn('c1', { presentation: 'chat' }).current.attachment).toEqual({
        state: 'idle',
      })
    },
  )

  it('says the chat is connecting while its live CLI moves onto the chat surface', () => {
    seedChats([{ id: 'c1', liveRunnerId: 'r1', phase: 'switching' }])
    seedFeed('c1')

    expect(attachmentOn('c1', { presentation: 'chat' }).current.connecting).toBe(
      'Connecting to Provider A…',
    )
  })

  it('says it is connecting while a dormant chat with history starts its CLI', () => {
    seedChats([{ id: 'c1', liveRunnerId: '', phase: 'starting' }])
    seedFeed('c1')

    expect(attachmentOn('c1', { presentation: 'chat' }).current.connecting).toBe(
      'Connecting to Provider A…',
    )
  })

  it('says nothing about connecting once the switch has landed', () => {
    seedChats([{ id: 'c1', liveRunnerId: 'r1', phase: 'live' }])
    seedFeed('c1')

    expect(attachmentOn('c1', { presentation: 'chat' }).current.connecting).toBeUndefined()
  })

  describe('when the chat’s host does not answer', () => {
    const downHost = () => {
      pairRemoteHost('h1')
      getOrCreateHostRuntime('h1').getState().setStatus('down')
      seedChats([{ id: 'c1' }])
      seedFeed('c1')
    }
    afterEach(() => {
      resetHostWorld()
      destroyHostRuntime('h1')
      useConnectionStore.setState({ status: 'connected' })
    })

    it('cannot send, and is offline, until the host is back up', () => {
      downHost()
      const result = attachmentOn('c1', { hostId: 'h1' })
      expect([result.current.offline, result.current.canSend]).toEqual([true, false])
      act(() => getOrCreateHostRuntime('h1').getState().setStatus('up'))
      expect([result.current.offline, result.current.canSend]).toEqual([false, true])
    })

    it('is offline when the local daemon’s socket is down', () => {
      useConnectionStore.setState({ status: 'disconnected' })
      seedChats([{ id: 'c1' }])
      expect(attachmentOn('c1').current.offline).toBe(true)
    })

    it('starts no session on it', () => {
      const resume = vi.spyOn(commandsApi, 'resumeChat').mockResolvedValue('r1')
      downHost()
      attachmentOn('c1', { hostId: 'h1' }).current.startSession()
      expect(resume).not.toHaveBeenCalled()
    })
  })

  it.each([
    ['the list has not named yet', undefined, true],
    ['being made', 'pending' as const, false],
    ['that failed to be made', 'failed' as const, false],
  ])('takes words for a thread %s: %s', (_name, state, takes) => {
    resetEntities()
    if (state) putEntities('thread', [threadRecord({ thread: 'c9', state })], 'local')
    expect(attachmentOn('c9').current.canSend).toBe(takes)
    resetEntities()
  })

  it.each(['pending', 'failed'] as const)(
    'starts no session while the thread is %s, and starts one as usual once it is ready',
    (state) => {
      const resume = vi.spyOn(commandsApi, 'resumeChat').mockResolvedValue('r1')
      const thread = (held: 'pending' | 'failed' | 'ready') =>
        putEntities('thread', [threadRecord({ thread: 'c1', state: held })], 'local')
      resetEntities()
      seedChats([{ id: 'c1' }])
      seedFeed('c1')
      thread('ready')
      const result = attachmentOn('c1')
      const heldFromReady = result.current.startSession

      act(() => thread(state))
      expect(result.current.attachment).toEqual({ state: 'pending' })
      heldFromReady()
      result.current.startSession()
      expect(resume).not.toHaveBeenCalled()

      act(() => thread('ready'))
      expect(result.current.attachment).toEqual({ state: 'idle' })
      result.current.startSession()
      expect(resume).toHaveBeenCalledExactlyOnceWith('w1', 'c1')
      resetEntities()
    },
  )

  it('starts a session from the chat as it is when called, never a live or unknown one', () => {
    const resume = vi.spyOn(commandsApi, 'resumeChat').mockResolvedValue('r1')
    seedChats([{ id: 'c1' }])
    const stale = attachmentOn('c1').current.startSession
    act(() => seedChats([{ id: 'c1', liveRunnerId: 'r1' }]))
    stale()
    attachmentOn('c9').current.startSession()
    expect(resume).not.toHaveBeenCalled()
  })
})
