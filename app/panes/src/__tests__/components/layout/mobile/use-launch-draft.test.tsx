import { renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const { createChat } = vi.hoisted(() => ({ createChat: vi.fn(() => Promise.resolve('chat-1')) }))
vi.mock('@/features/agent/api/chat/agent-chat-creates', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/features/agent/api/chat/agent-chat-creates')>()),
  createChat,
}))

import { useLaunchDraft } from '@/components/layout/mobile/use-launch-draft'
import { promoteDraftThread } from '@/components/layout/draft/draft-promote'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import { resetEntities, seedProjects } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import type { HostedSpace } from '@/core/entities/hosted-space'
import { isDraftChatId } from '@/features/agent/lib/chat/draft-chat'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'

const navigate = vi.fn(() => Promise.resolve())

function activeChatId(): string | null {
  const { panes, activePaneId } = windowPaneStore.getState()
  return panes[activePaneId]?.chatId ?? null
}

beforeEach(() => {
  resetWindowPaneStoreForTests()
  windowPaneStore.setState({ activeProjectId: 'p1' })
  windowPaneStore
    .getState()
    .paneActions.openChat('last-chat', { projectId: 'p1', workspaceId: 'home-1' })
  navigate.mockClear()
  createChat.mockClear()
})
afterEach(() => resetWindowPaneStoreForTests())

describe('useLaunchDraft', () => {
  it('waits for the home workspace to resolve, leaving the restored chat meanwhile', async () => {
    const { rerender } = renderHook(
      ({ ws }: { ws: string | null }) => useLaunchDraft('p1', ws, navigate),
      { initialProps: { ws: null as string | null } },
    )
    expect(activeChatId()).toBe('last-chat')
    rerender({ ws: 'home-1' })
    await vi.waitFor(() => expect(isDraftChatId(activeChatId())).toBe(true))
  })

  it('opens the draft once per launch, not again on later renders', async () => {
    const { rerender } = renderHook(() => useLaunchDraft('p1', 'home-1', navigate))
    await vi.waitFor(() => expect(isDraftChatId(activeChatId())).toBe(true))
    windowPaneStore
      .getState()
      .paneActions.openChat('picked', { projectId: 'p1', workspaceId: 'home-1' })
    rerender()
    expect(activeChatId()).toBe('picked')
  })

  it('starts the thread in the Space it opened from and sends the first message', async () => {
    resetEntities()
    seedProjects([{ id: 'p1', name: 'crowbar', path: '/c' } as unknown as HostedSpace])
    useAgentProvidersStore.getState().setProviders([{ id: 'claude', enabled: true } as never])
    const posted = vi.fn(async () => Response.json({ success: true, data: {} }, { status: 201 }))
    vi.stubGlobal('fetch', posted)
    renderHook(() => useLaunchDraft('p1', 'p1', navigate))
    await vi.waitFor(() => expect(isDraftChatId(activeChatId())).toBe(true))

    const prompt = { text: 'hello', provider: 'claude', model: '', effort: '' }
    const paneId = windowPaneStore.getState().activePaneId
    await expect(promoteDraftThread(paneId, prompt, () => '')).resolves.toBe(true)

    const [url, init] = posted.mock.calls[0] as unknown as [string, RequestInit]
    expect(url).toContain('/v1/spaces/p1/threads')
    expect(JSON.parse(init.body as string)).toMatchObject({ folder: '', prompt: 'hello' })
    vi.unstubAllGlobals()
  })

  it.each([
    {
      name: 'lands a cold launch on a blank draft in the project home, over the last chat',
      project: 'p1',
      home: 'home-1',
      draft: true,
    },
    {
      name: 'does nothing with no project to open a draft in',
      project: null,
      home: null,
      draft: false,
    },
    {
      name: 'does nothing before the project’s home workspace resolves',
      project: 'p1',
      home: null,
      draft: false,
    },
  ])('$name', async ({ project, home, draft }) => {
    renderHook(() => useLaunchDraft(project, home, navigate))
    await vi.waitFor(() => expect(isDraftChatId(activeChatId())).toBe(draft))
    expect(createChat).not.toHaveBeenCalled()
  })
})
