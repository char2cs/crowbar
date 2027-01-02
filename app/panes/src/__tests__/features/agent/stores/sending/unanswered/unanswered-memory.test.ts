import { act } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi, type MockInstance } from 'vitest'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'
import { deferred } from '@/__tests__/__fixtures__/deferred'
import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import { chatStore } from '@/features/agent/stores/chat-store'
import { sendPrompt } from '@/features/agent/stores/sending/prompt-sender'

const SAVED = 'crowbar:unanswered:v1:c1'
const accepted = { runnerId: 'r1', terminalSessionId: 'pty1' }
let submit: MockInstance<typeof commands.submitAgentPrompt>

beforeEach(() => {
  resetChatStore()
  localStorage.clear()
  submit = vi.spyOn(commands, 'submitAgentPrompt').mockResolvedValue(accepted)
})

afterEach(() => vi.restoreAllMocks())

const openTexts = () => (chatStore.getState().unanswered.c1 ?? []).map((held) => held.text)
const sentId = () => String(submit.mock.calls[0]?.[0].clientRequestId)

function restart() {
  const onDisk = localStorage.getItem(SAVED)
  resetChatStore()
  if (onDisk) localStorage.setItem(SAVED, onDisk)
}

describe('a page that ends before the answer', () => {
  it.each([
    { name: 'it did not arrive', arrives: false, left: ['in the air'] },
    { name: 'it arrived', arrives: true, left: [] },
  ])('offers the message again after a start, unsent: $name', async ({ arrives, left }) => {
    seedFeed('c1', [])
    submit.mockReturnValueOnce(deferred<typeof accepted>().promise)
    sendPrompt('w1', 'c1', { text: 'in the air' })

    restart()
    seedFeed('c1', arrives ? [ledger('c1').queue(sentId(), 'in the air')] : [])

    expect(openTexts()).toEqual(left)
    expect(submit).toHaveBeenCalledTimes(1)
  })

  it('keeps nothing of what was answered', async () => {
    seedFeed('c1', [])
    sendPrompt('w1', 'c1', { text: 'taken' })
    await act(async () => {})
    restart()
    seedFeed('c1', [])
    expect(openTexts()).toEqual([])
  })
})
