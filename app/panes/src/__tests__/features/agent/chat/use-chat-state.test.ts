import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, onTestFinished, vi } from 'vitest'
import type { AgentChatViewProps } from '@/features/agent/chat/view/agent-chat-view-props'
import { useChatState } from '@/features/agent/chat/use-chat-state'
import * as uploads from '@/features/agent/composer/attach/upload-draft-files'
import { changeDraftFiles } from '@/features/agent/composer/draft/persist/draft-file'
import { readDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { chatStore } from '@/features/agent/stores/chat-store'
import * as platform from '@/lib/shell/platform'
import { ApiError } from '@/lib/errors/problem/api-error'
import { applyFeedFrame, failFeed, openFeed } from '@/features/agent/stores/feed/feed-folds'
import { enterShell, leaveShell } from '@/__tests__/__fixtures__/shell/in-shell'
import { ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'

const propsOf = (over: Partial<AgentChatViewProps> = {}) =>
  ({
    wsId: 'ws-1',
    chatId: 'chat-1',
    providerId: 'claude',
    provider: 'claude',
    providers: [],
    live: true,
    canSend: true,
    active: true,
    visible: true,
    isActivePane: true,
    model: '',
    effort: '',
    onOpenTerminal: () => undefined,
    ...over,
  }) as unknown as AgentChatViewProps

beforeEach(() => {
  chatStore.setState({ feeds: {}, sending: {}, refused: {}, unanswered: {} })
  localStorage.clear()
  openFeed('chat-1')
  applyFeedFrame('chat-1', { type: 'ready', epoch: 'e1' })
})

describe('useChatState', () => {
  it.each([
    { name: 'is blank while the live feed has no rows', rows: 0, blank: true },
    { name: 'stops being blank once a prompt lands', rows: 1, blank: false },
  ])('$name', ({ rows, blank }) => {
    const { result } = renderHook(() => useChatState(propsOf()))
    act(() => {
      if (rows > 0) applyFeedFrame('chat-1', { type: 'row', row: ledger().prompt('r1', 'hi') })
    })
    expect(result.current.blank.blank).toBe(blank)
  })

  it.each([
    { name: 'an empty chat on the phone', phone: true, rows: 0, said: /isn’t loaded yet/ },
    { name: 'a filled chat on the phone', phone: true, rows: 1, said: /keeps trying/ },
    { name: 'an empty chat on a computer', phone: false, rows: 0, said: /keeps trying/ },
  ])('leaves the reason to the page of $name', ({ phone, rows, said }) => {
    vi.spyOn(platform, 'isPhone').mockReturnValue(phone)
    onTestFinished(() => void vi.restoreAllMocks())
    if (rows > 0) applyFeedFrame('chat-1', { type: 'row', row: ledger().prompt('r1', 'hi') })
    failFeed('chat-1')
    const { result } = renderHook(() => useChatState(propsOf()))
    expect(result.current.feed.unfollowed).toMatch(said)
  })

  it('labels the provider by its id when the catalogue does not know it', () => {
    const { result } = renderHook(() => useChatState(propsOf({ providerId: 'mystery' })))
    expect(result.current.view.providerLabel).toBe('mystery')
  })

  it('asks for what is left to send once the host answers', async () => {
    await changeDraftFiles('chat-1', () => [{ path: '/tmp/a.txt', name: 'a.txt' }])
    const uploaded = vi.spyOn(uploads, 'uploadDraftFiles').mockResolvedValue(['[a.txt](ref)'])
    chatStore.setState({ feeds: {} })
    openFeed('chat-1')
    renderHook(() => useChatState(propsOf()))
    expect(uploaded).not.toHaveBeenCalled()

    act(() => applyFeedFrame('chat-1', { type: 'ready', epoch: 'e1' }))

    await waitFor(() => expect(readDraft('chat-1')).toBe('[a.txt](ref)'))
    expect(uploaded).toHaveBeenCalledOnce()
  })
  it('sends what is left again each time the computer is back', async () => {
    await changeDraftFiles('chat-1', () => [{ path: '/tmp/a.txt', name: 'a.txt' }])
    const away = new ApiError('away', 503, 'host_unreachable')
    const upload = vi.spyOn(uploads, 'uploadDraftFiles').mockRejectedValueOnce(away)
    upload.mockResolvedValue(['[a.txt](ref)'])
    const { result, rerender } = renderHook(useChatState, { initialProps: propsOf() })
    await waitFor(() => expect(upload).toHaveBeenCalledOnce())
    await waitFor(() => expect(result.current.feed.unsentFiles).toHaveLength(1))

    rerender(propsOf({ offline: true }))
    rerender(propsOf({ offline: false }))

    await waitFor(() => expect(readDraft('chat-1')).toBe('[a.txt](ref)'))
    await waitFor(() => expect(result.current.feed.unsentFiles).toBeUndefined())
  })

  it('has the shell open another thread, which a page cannot show by itself', () => {
    const post = vi.fn()
    enterShell().post = post
    onTestFinished(leaveShell)
    const { result } = renderHook(() => useChatState(propsOf()))

    act(() => result.current.actions.rowActions.openChat('chat-2'))

    const asked = post.mock.calls.map(([frame]) => JSON.parse(String(frame)) as unknown)
    expect(asked).toContainEqual(
      expect.objectContaining({
        kind: 'pane.open',
        typeId: 'core.chat',
        params: { threadId: 'chat-2' },
      }),
    )
  })
})
