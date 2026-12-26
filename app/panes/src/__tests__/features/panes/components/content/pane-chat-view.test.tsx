import { createElement } from 'react'
import { act, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'

vi.mock('@/features/agent/pane/agent-chat-pane-gate', () => ({
  AgentChatPaneGate: () =>
    createElement(
      'div',
      null,
      createElement('p', null, 'transcript message'),
      createElement('textarea', { 'data-testid': 'chat-surface' }),
    ),
}))

type Module = typeof import('@/features/panes/components/content/pane-chat-view') &
  typeof import('@/features/panes/lib/chat/chat-surface-loader')

await Promise.all([
  import('@/features/panes/components/content/pane-chat-view'),
  import('@/features/panes/lib/chat/chat-surface-loader'),
])

async function freshModule(): Promise<Module> {
  vi.resetModules()
  const { bindCore } = await import('@/entries/bind-core')
  bindCore()
  const [view, loader] = await Promise.all([
    import('@/features/panes/components/content/pane-chat-view'),
    import('@/features/panes/lib/chat/chat-surface-loader'),
  ])
  return { ...view, ...loader }
}

type Active = 'active' | 'inactive'

function renderView({ PaneChatView }: Module) {
  const view = (isActivePane: Active) =>
    createElement(PaneChatView, {
      ref: null,
      paneId: 'p1',
      chatId: 'c1',
      runnerId: '',
      wsId: 'w1',
      chatWsId: 'w1',
      chatStore: createWorkspaceStore('w1'),
      hidden: false,
      basis: null,
      alongsideEditor: false,
      chatFillsPane: true,
      isBottomPane: false,
      isActivePane: isActivePane === 'active',
      isVisible: true,
    })
  const { rerender } = render(view('active'))
  return { blur: () => rerender(view('inactive')) }
}

describe('PaneChatView chat surface loading', () => {
  let mod: Module
  beforeEach(async () => {
    vi.useRealTimers()
    mod = await freshModule()
  })

  it.each([
    ['waits for the chat surface chunk when it was not preloaded', 'cold'],
    ['renders the chat surface in the first commit once it was preloaded', 'preloaded'],
  ])('%s', async (_, preload) => {
    if (preload === 'preloaded') await mod.preloadAgentChatPane()

    renderView(mod)
    if (preload === 'cold') {
      expect(screen.queryByTestId('chat-surface')).toBeNull()
      await act(async () => {})
    }

    expect(screen.getByTestId('chat-surface')).toBeTruthy()
  })

  it('keeps the same chat surface when it re-renders after the chunk lands', async () => {
    const mod = await freshModule()
    const { blur } = renderView(mod)
    await act(async () => {})
    const surface = screen.getByTestId('chat-surface')

    blur()

    expect(screen.getByTestId('chat-surface')).toBe(surface)
  })
})
