import { act, fireEvent, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ledger, seedFeed, spokenIn } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import {
  box,
  drawChatView as draw,
  grabbed,
  markdown,
  press,
  submitted,
  type,
} from '@/__tests__/__fixtures__/chat/agent-chat-view'
import { slashCatalog } from '@/__tests__/__fixtures__/chat/agent-chat'
import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import * as reads from '@/features/agent/api/chat/agent-chat-reads'
import { loadPromptStashes } from '@/features/agent/composer/draft/stash/prompt-stash-persistence'
import { ApiError } from '@/lib/errors/problem/api-error'
import { chatStore } from '@/features/agent/stores/chat-store'

beforeEach(() => {
  chatStore.setState({ feeds: {}, sending: {}, refused: {}, unanswered: {} })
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
    const requestId = String(submit.mock.calls[0]?.[0].clientRequestId)
    act(() => seedFeed('c1', [l.prompt(requestId, 'never mind')]))
    expect(markdown()).toBe('')

    fireEvent.click(screen.getByRole('button', { name: 'Stop this turn' }))

    expect(retract).toHaveBeenCalledWith(
      'w1',
      'c1',
      expect.objectContaining({ requestId: requestId, reach: 'anywhere' }),
    )
    await waitFor(() => expect(markdown()).toBe('never mind'))
  })

  it('Edit on a queued message takes it out and puts it in the composer', async () => {
    const retract = vi
      .spyOn(commands, 'retractPrompt')
      .mockResolvedValue({ state: 'retracted', text: 'see [notes](chats/c1/a.md)' })
    const l = ledger('c1', 4)
    const queued = l.queue('q1', 'see [notes](chats/c1/a.md)')
    seedFeed('c1', [...spokenIn('c1'), queued])
    draw('c1')

    await act(async () =>
      fireEvent.click(screen.getByRole('button', { name: 'Edit queued message' })),
    )

    expect(retract).toHaveBeenCalledWith(
      'w1',
      'c1',
      expect.objectContaining({ requestId: 'q1', reach: 'queued' }),
    )
    expect(markdown()).toBe('see [notes](chats/c1/a.md)')
  })

  it.each([
    { name: 'into an empty field', typed: '', landed: 'take back' },
    { name: 'after what was typed', typed: 'new thought', landed: 'new thought\n\ntake back' },
  ])('Edit holds the field from the tap on and puts the text $name', async ({ typed, landed }) => {
    const answer = heldRetract()
    seedFeed('c1', [...spokenIn('c1'), ledger('c1', 4).queue('q1', 'take back')])
    draw('c1')
    if (typed) await type(typed)
    act(() => box().blur())

    fireEvent.click(screen.getByRole('button', { name: 'Edit queued message' }))
    expect(box()).toHaveFocus()
    await act(async () => answer({ state: 'retracted', text: 'take back' }))

    expect(markdown()).toBe(landed)
    expect(box()).toHaveFocus()
    const end = grabbed.editor!.api.end([])
    expect(grabbed.editor!.selection).toEqual({ anchor: end, focus: end })
  })

  it('puts a message the daemon refused back in the composer, and says why', async () => {
    vi.spyOn(commands, 'submitAgentPrompt').mockRejectedValue(new ApiError('no such model', 400))
    seedFeed('c1', spokenIn('c1'))
    draw('c1')
    await type('do not lose me')
    await press('Enter')

    await waitFor(() => expect(markdown()).toBe('do not lose me'))
    expect(screen.getByTestId('agent-send-failure')).toHaveTextContent('Your message was not sent')
  })

  const caret = { path: [0, 0], offset: 4 }

  it.each([
    {
      name: 'after what was typed while the retract was out',
      text: 'take back',
      meanwhile: async () => {
        await type('new thought')
        act(() => grabbed.editor!.tf.select(caret))
      },
      landed: () => {
        expect(markdown()).toBe('new thought\n\ntake back')
        expect(grabbed.editor!.selection).toEqual({ anchor: caret, focus: caret })
      },
    },
    {
      name: 'in a stash when the composer closed before the answer',
      text: 'keep me',
      meanwhile: async (view: ReturnType<typeof draw>) => view.unmount(),
      landed: () => {
        expect(loadPromptStashes('w1', 'c1').map((stash) => stash.markdown)).toEqual(['keep me'])
      },
    },
  ])('puts the taken-back text $name', async ({ text, meanwhile, landed }) => {
    const answer = heldRetract()
    const l = ledger('c1', 4)
    seedFeed('c1', [...spokenIn('c1'), l.prompt('r1', text)])
    const view = draw('c1')

    await press('Escape')
    await meanwhile(view)
    await act(async () => answer({ state: 'retracted', text }))

    landed()
  })
})
