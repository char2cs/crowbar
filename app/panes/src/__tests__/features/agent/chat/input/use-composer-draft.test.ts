import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { promptStashRegistry } from '@/features/agent/stores/prompt/prompt-stash-registry'
import { useComposerDraft } from '@/features/agent/chat/input/use-composer-draft'
import {
  loadPromptStashes,
  stashPrompt,
} from '@/features/agent/composer/draft/stash/prompt-stash-persistence'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'

import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import * as feeds from '@/features/agent/stores/feed/chat-feed'
import * as hosts from '@/lib/host/host-resolve'
import {
  discardPrompt,
  discardUnsent,
  holdForTerminal,
  sendPrompt,
} from '@/features/agent/stores/outbox/chat-outbox'
import { chatStore } from '@/features/agent/stores/chat-store'
import { ApiError } from '@/lib/errors/problem/api-error'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { resetChatStore } from '@/__tests__/__fixtures__/chat/agent-chat'

const stored = () => loadPromptStashes('w1', 'c1').map((stash) => stash.markdown)

function renderComposer() {
  return renderHook(() =>
    useComposerDraft({
      wsId: 'w1',
      chatId: 'c1',
      providerId: 'claude',
      catalogActive: false,
      history: { reset: () => {} },
    }),
  )
}

beforeEach(() => localStorage.clear())

describe('useComposerDraft — stashed prompts', () => {
  it.each([
    { name: 'restores a lone stash straight away', held: ['the only one'], open: false, kept: [] },
    {
      name: 'opens the picker over several, changing nothing until one is chosen',
      held: ['older', 'newer'],
      open: true,
      kept: ['newer', 'older'],
    },
  ])('$name', ({ held, open, kept }) => {
    for (const words of held) stashPrompt(promptStashRegistry, 'w1', 'c1', words)
    const { result } = renderComposer()

    act(() => result.current.openStashes())

    expect(result.current.stashPickerOpen).toBe(open)
    expect(stored()).toEqual(kept)
  })

  it('keeps a stash added meanwhile when restoring another', () => {
    stashPrompt(promptStashRegistry, 'w1', 'c1', 'older')
    const { result } = renderComposer()
    const older = result.current.stashes[0]

    act(() => {
      stashPrompt(promptStashRegistry, 'w1', 'c1', 'the failed prompt')
    })
    const listed = result.current.stashes.map((stash) => stash.markdown)
    expect(listed).toEqual(['the failed prompt', 'older'])
    act(() => result.current.restoreStash(older))

    expect(stored()).toEqual(['the failed prompt'])
  })
})

function fakeEditor(typed: string): Partial<ChatMarkdownEditorHandle> {
  const chunks = [typed]
  return {
    getMarkdown: () => chunks.join('\n\n'),
    setMarkdown: (next) => void chunks.splice(0, chunks.length, next),
    appendMarkdown: (next) => void chunks.push(next),
  }
}

function composing(typed: string) {
  const rendered = renderComposer()
  const handle = fakeEditor(typed)
  rendered.result.current.editorRef.current = handle as ChatMarkdownEditorHandle
  return { ...rendered, shown: () => handle.getMarkdown?.() }
}

describe('useComposerDraft — taking a prompt in to edit', () => {
  it.each([
    { name: 'an empty composer takes it and stashes nothing', typed: '', kept: [] },
    { name: 'text already typed moves to the stash', typed: 'half typed', kept: ['half typed'] },
  ])('$name', ({ typed, kept }) => {
    const { result, shown } = composing(typed)

    act(() => result.current.editInstead('the queued one'))

    expect(shown()).toBe('the queued one')
    expect(stored()).toEqual(kept)
  })

  it('keeps both in the composer when the typed text cannot be stashed', () => {
    const long = 'x'.repeat(70 * 1024)
    const { result, shown } = composing(long)

    act(() => result.current.editInstead('the queued one'))

    expect(shown()).toBe(`${long}\n\nthe queued one`)
  })
})

describe('useComposerDraft — restoring the stash of an unsent message', () => {
  const outbox = () => chatStore.getState().outbox.c1 ?? []
  const send = (text: string) => sendPrompt('w1', 'c1', { text })

  beforeEach(() => {
    resetChatStore()
    vi.spyOn(hosts, 'chatHostOf').mockReturnValue('local')
    vi.spyOn(feeds, 'attachFeed').mockReturnValue(() => {})
  })
  afterEach(() => {
    discardUnsent('c1')
    vi.restoreAllMocks()
  })

  function queued(text: string) {
    const l = ledger('c1')
    seedFeed('c1', [l.prompt('r0', 'earlier'), l.start('turn-0', 'r0')])
    send(text)
    return () => seedFeed('c1', [l.end('turn-0')])
  }

  async function failed(text: string) {
    seedFeed('c1', [])
    vi.spyOn(commands, 'submitAgentPrompt').mockRejectedValue(new ApiError('no such model', 400))
    await act(async () => void send(text))
  }

  it.each([
    ['queued', queued],
    ['failed', failed],
  ])('takes a %s message out of the outbox and keeps what was typed', async (_, leave) => {
    await leave('the unsent one')
    const { result, shown } = composing('half typed')

    act(() => result.current.openStashes())

    expect(outbox()).toEqual([])
    expect(shown()).toBe('the unsent one')
    expect(stored()).toEqual(['half typed'])
  })

  it('offers no second copy of a message that has started sending', () => {
    const endTurn = queued('on its way')
    vi.spyOn(commands, 'submitAgentPrompt').mockReturnValue(new Promise(() => {}))
    const { result, shown } = composing('')
    const listed = result.current.stashes[0]
    act(() => void endTurn())

    act(() => result.current.restoreStash(listed))

    expect(outbox()).toMatchObject([{ state: 'sending' }])
    expect(shown()).toBe('')
  })

  async function blocked() {
    seedFeed('c1', [])
    const submit = vi
      .spyOn(commands, 'submitAgentPrompt')
      .mockRejectedValueOnce(new ApiError('bad gateway', 502))
      .mockResolvedValue({ runnerId: 'r1', terminalSessionId: 'pty1' })
    await act(async () => void send('first'))
    await act(async () => void send('second'))
    const sent = () => submit.mock.calls.map(([options]) => options.text)
    return { sent, requestId: outbox()[0].requestId }
  }

  const restoreFirst = (_: string, { result }: ReturnType<typeof composing>) => {
    const first = result.current.stashes.find((stash) => stash.markdown === 'first')!
    act(() => result.current.restoreStash(first))
  }
  const discardFirst = (requestId: string) => act(() => discardPrompt('c1', requestId))

  it.each([
    ['restored', restoreFirst],
    ['discarded', discardFirst],
  ])('sends the one waiting behind a failed message once it is %s', async (_, leave) => {
    const { sent, requestId } = await blocked()
    const composer = composing('')
    expect(sent()).toEqual(['first'])

    await act(async () => void leave(requestId, composer))

    expect(sent()).toEqual(['first', 'second'])
  })

  it('sends nothing while the chat is held for its terminal', async () => {
    const { sent, requestId } = await blocked()
    const release = holdForTerminal('c1')

    await act(async () => void discardFirst(requestId))

    expect(sent()).toEqual(['first'])
    act(() => release())
  })
})

describe('useComposerDraft — another thread', () => {
  it('types the @ for the person and offers threads alone', () => {
    const { result } = composing('')
    const insertTrigger = vi.fn()
    result.current.editorRef.current!.insertTrigger = insertTrigger

    act(() => result.current.mentionThread())

    expect(insertTrigger).toHaveBeenCalledExactlyOnceWith('@')
    expect(result.current.mention.threadsOnly).toBe(true)
  })
})
