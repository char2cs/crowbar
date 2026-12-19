type AgentChatPaneComponent =
  typeof import('@/features/agent/components/pane/agent-chat-pane-gate').AgentChatPaneGate

class AgentChatPaneLoader {
  private loaded: AgentChatPaneComponent | null = null

  current(): AgentChatPaneComponent | null {
    return this.loaded
  }

  async preload(): Promise<AgentChatPaneComponent> {
    const module = await import('@/features/agent/components/pane/agent-chat-pane-gate')
    this.loaded = module.AgentChatPaneGate
    return this.loaded
  }
}

const loader = new AgentChatPaneLoader()

export function loadedAgentChatPane(): AgentChatPaneComponent | null {
  return loader.current()
}

export function preloadAgentChatPane(): Promise<AgentChatPaneComponent> {
  return loader.preload()
}
