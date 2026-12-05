import { act, fireEvent, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ledger, seedFeed, spokenIn } from '@/__tests__/__fixtures__/ledger-rows'
import {
  drawChatView as draw,
  grabbed,
  markdown,
  press,
  submitted,
  type,
} from '@/__tests__/__fixtures__/agent-chat-view'
import { slashCatalog } from '@/__tests__/__fixtures__/agent-chat'
import * as commands from '@/features/agent/api/agent-chat-commands'
import * as reads from '@/features/agent/api/agent-chat-reads'
import { loadPromptStashes } from '@/features/agent/composer/lib/prompt-stash-persistence'
import { chatStore } from '@/features/agent/stores/chat-store'

beforeEach(() => {
  chatStore.setState({ feeds: {}, outbox: {} })
  localStorage.clear()
  vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response('{}'))
  vi.spyOn(reads, 'getSlashCatalog').mockResolvedValue(slashCatalog())
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('usePromptTakeBack in the chat view', () => {
  const heldRetract = () => {
    let answer: (value: { state: 'retracted'; text: string }) => void = () => {}
    vi.spyOn(commands, 'retractPrompt').mockReturnValue(new Promise((r) => (answer = r)) as never)
    return (value: { state: 'retracted'; text: string }) => answer(value)
  }

  it('symptom 5: Stop before the turn begins puts the retracted text back', async () => {
    const submit = submitted()
    const retract = vi
      .spyOn(commands, 'retractPrompt')
      .mockResolvedValue({ state: 'retracted', text: 'never mind' })
    const l = ledger('c1', 4)
    seedFeed('c1', spokenIn('c1'))
    draw('c1', { live: false })

    await type('never mind')
    await press('Enter')
    await waitFor(() => expect(submit).toHaveBeenCalledTimes(1))
    const requestId = String(submit.mock.calls[0]?.[3])
    act(() => seedFeed('c1', [l.prompt(requestId, 'never mind')]))
    expect(markdown()).toBe('')

    fireEvent.click(screen.getByRole('button', { name: 'Stop this turn' }))

    expect(retract).toHaveBeenCalledWith('w1', 'c1', requestId)
    await waitFor(() => expect(markdown()).toBe('never mind'))
  })

  it('puts the taken-back text after what was typed while the retract was out', async () => {
    const answer = heldRetract()
    const l = ledger('c1', 4)
    seedFeed('c1', [...spokenIn('c1'), l.prompt('r1', 'take back')])
    draw('c1')

    await press('Escape')
    await type('new thought')
    const caret = { path: [0, 0], offset: 4 }
    act(() => grabbed.editor!.tf.select(caret))
    await act(async () => answer({ state: 'retracted', text: 'take back' }))

    expect(markdown()).toBe('new thought\n\ntake back')
    expect(grabbed.editor!.selection).toEqual({ anchor: caret, focus: caret })
  })

  it('keeps taken-back text as a stash when the composer closed before the answer', async () => {
    const answer = heldRetract()
    const l = ledger('c1', 4)
    seedFeed('c1', [...spokenIn('c1'), l.prompt('r1', 'keep me')])
    const view = draw('c1')

    await press('Escape')
    view.unmount()
    await act(async () => answer({ state: 'retracted', text: 'keep me' }))

    expect(loadPromptStashes('w1', 'c1').map((stash) => stash.markdown)).toEqual(['keep me'])
  })
})
