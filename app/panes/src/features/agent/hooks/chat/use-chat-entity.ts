import { useStore } from 'zustand'
import type { AgentChat } from '@/core/entities/wire/chat/agent-chat'
import type { AgentTelemetry } from '@/features/agent/api/usage/agent-telemetry'
import { entityOf, entityStore } from '@/core/entities/entity/entity-store'
import { useChatHost } from '@/lib/host/host-resolve'
import { selectAgentChat, selectRunnerChat, useSelect } from '@/core/entities/selection/select'

export function useChatField<T>(chatId: string, pick: (chat: AgentChat | undefined) => T): T {
  return useSelect((s) => pick(selectAgentChat(s, chatId)))
}

export function useShownChatId(runnerId: string, chatId: string): string {
  const runnerChatId = useSelect((s) => (runnerId ? selectRunnerChat(s, runnerId) : ''))
  return runnerChatId || chatId
}

export function useChatWorking(chatId: string): boolean {
  return useChatField(chatId, (c) => c?.working ?? false)
}

export function useChatTelemetry(chatId: string): AgentTelemetry | null {
  const hostId = useChatHost(chatId)
  return useStore(entityStore, (s) =>
    hostId ? (entityOf(s, 'telemetry', hostId, chatId) ?? null) : null,
  )
}

export function limitResetsAt(telemetry: AgentTelemetry | null): string | undefined {
  const windows = (telemetry?.rateLimits ?? []).filter(
    (window) => window.resetsAt && window.usedPercent !== undefined,
  )
  if (windows.length === 0) return undefined
  return windows.reduce((worst, next) =>
    (next.usedPercent ?? 0) > (worst.usedPercent ?? 0) ? next : worst,
  ).resetsAt
}
