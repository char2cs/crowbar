import { describe, expect, it, vi } from 'vitest'

vi.mock('@/features/agent/components/pane/agent-chat-pane-gate', () => ({
  AgentChatPaneGate: () => null,
}))

async function freshLoader() {
  vi.resetModules()
  return import('@/features/panes/lib/chat/chat-surface-loader')
}

describe('chat surface loader', () => {
  it('has nothing loaded until the chunk is preloaded', async () => {
    const loader = await freshLoader()
    expect(loader.loadedAgentChatPane()).toBeNull()
  })

  it('hands out the loaded component once preloaded, and the same one on every call', async () => {
    const loader = await freshLoader()
    const pane = await loader.preloadAgentChatPane()
    expect(loader.loadedAgentChatPane()).toBe(pane)
    expect(await loader.preloadAgentChatPane()).toBe(pane)
  })
})
