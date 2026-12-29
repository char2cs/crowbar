import type { AgentTerminalWait } from '@/core/entities/wire/chat/agent-terminal-wait'
import type { SlashCatalog } from '@/features/agent/api/slash-catalog'
import type { SlashCatalogItem } from '@/features/agent/api/slash-catalog-item'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { chatStore } from '@/features/agent/stores/chat-store'
import { entityStore } from '@/core/entities/entity/entity-store'
import { followChatLifecycle } from '@/features/agent/stores/chat-lifecycle'
import {
  forgetEntities,
  markProjectsSynced,
  putEntities,
  type ChatEntity,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'

let clock = 1_000
const written = new Map<string, ChatEntity>()

export function nextVersion(): number {
  clock += 1
  return clock
}

const UNLISTED_REPO = 'unlisted-repo'

export function chatSnapshot(chat: Partial<ChatEntity> & { id: string }): ChatEntity {
  return {
    projectId: 'p1',
    spaceId: chat.projectId ?? 'p1',
    repoId: UNLISTED_REPO,
    workspaceId: 'w1',
    title: '',
    liveRunnerId: '',
    terminalSessionId: '',
    activeProviderId: '',
    working: false,
    createdAt: '2026-01-01T00:00:00Z',
    order: 0,
    parentId: '',
    phase: chat.liveRunnerId ? 'live' : 'dormant',
    ...chat,
    version: chat.version ?? nextVersion(),
  }
}

export function releaseOutboxHolds(): void {
  const chatIds = Object.keys(chatStore.getState().outbox)
  const stop = followChatLifecycle()
  for (const id of chatIds) writeChat({ id })
  forgetEntities('chat', chatIds)
  stop()
}

export function resetChatStore(): void {
  releaseOutboxHolds()
  chatStore.setState({
    feeds: {},
    outbox: {},
    presentations: {},
    expanded: {},
    scrollPositions: {},
  })
  written.clear()
  entityStore.setState((s) => ({ byKind: { ...s.byKind, chat: {}, thread: {}, telemetry: {} } }))
}

export function writeChat(chat: Partial<ChatEntity> & { id: string }): void {
  const held = entityStore.getState().byKind.chat[chat.id]?.data
  const data = chatSnapshot({ ...written.get(chat.id), ...held, ...chat, version: nextVersion() })
  written.set(chat.id, data)
  putEntities('chat', [data])
}

export function setChatWorking(chatId: string, working: boolean): void {
  writeChat({ id: chatId, working })
}

export function setChatTerminalWait(chatId: string, wait: AgentTerminalWait | null): void {
  writeChat({ id: chatId, terminalWait: wait ?? undefined })
}

export function seedChats(chats: Array<Partial<ChatEntity> & { id: string }>): void {
  for (const chat of chats) writeChat(chat)
  markProjectsSynced()
}

export function setProviders(providers: AgentProvider[]): void {
  useAgentProvidersStore.setState({ status: 'ready', providers })
}

export function provider(id: string, displayName: string, over: Partial<AgentProvider> = {}) {
  return {
    id,
    displayName,
    icon: '<svg/>',
    connected: true,
    enabled: true,
    mcpEnabled: true,
    hotswap: true,
    modelSelect: false,
    effortSelect: false,
    compaction: false,
    hasTerminal: true,
    terminalStartHere: false,
    ...over,
  } satisfies AgentProvider
}

export function slashCatalog(
  items: SlashCatalogItem[] = [],
  terminal: string[] = [],
): SlashCatalog {
  const builtins = terminal.map((name) => ({
    ...{ id: name, kind: 'builtin' as const, label: `/${name}`, description: '' },
    ...{ insertText: `/${name} `, source: '', terminal: true },
  }))
  return {
    providerId: 'provider-b',
    completeness: 'model_visible',
    items: [...items, ...builtins],
    warnings: [],
  }
}

export function takingMidTurn(chatId: string): void {
  writeChat({ id: chatId, activeProviderId: 'mid-turn' })
  setProviders([provider('mid-turn', 'Mid-turn', { promptAcceptsDuring: ['turn'] })])
}
