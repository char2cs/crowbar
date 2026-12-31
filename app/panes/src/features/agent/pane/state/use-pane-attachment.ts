import { useCallback } from 'react'
import { useStore } from 'zustand'
import { entityOf, entityStore, type EntityState } from '@/core/entities/entity/entity-store'
import type { AgentChat } from '@/core/entities/wire/chat/agent-chat'
import { resumeChat } from '@/features/agent/api/chat/agent-chat-commands'
import type { ComposerRevival } from '@/features/agent/composer/draft/persist/composer-revival'
import { useChatField } from '@/features/agent/hooks/chat/use-chat-entity'
import { toastSpawnFailure } from '@/features/agent/lib/chat/spawn-error'
import { readSelect, selectAgentChat } from '@/core/entities/selection/select'
import { useHostDotState } from '@/features/hosts/components/use-host-status'
import { hostStatusOf } from '@/features/hosts/lib/probe/host-status'
import { hostIsUnreachable } from '@/features/hosts/lib/probe/host-tone'
import type { TerminalAttachment } from '@/features/agent/terminal/terminal-attachment'
import type { ChatPresentation } from '@/features/settings/lib/chat-presentation'

const REVIVING = 'reviving'
const PENDING = 'pending'
const CONNECTING_PHASES: (string | undefined)[] = ['starting', 'switching']

interface PaneAttachmentInputs {
  wsId: string
  hostId: string
  chatId: string
  providerName: string
  presentation: ChatPresentation
  promptReplacing: boolean
}

function isConnecting(phase: string | undefined): boolean {
  return CONNECTING_PHASES.includes(phase)
}

function attachmentOf(
  chat: Pick<AgentChat, 'liveRunnerId' | 'phase' | 'terminalSessionId'> | null,
  providerName: string,
): TerminalAttachment {
  if (!chat) return { state: PENDING }
  if (chat.liveRunnerId) return { state: 'attached', sessionId: chat.terminalSessionId || null }
  if (isConnecting(chat.phase)) return { state: REVIVING, message: `Starting ${providerName}…` }
  return { state: 'idle' }
}

function useAttachedChat(chatId: string) {
  const known = useChatField(chatId, (c) => c !== undefined)
  const liveRunnerId = useChatField(chatId, (c) => c?.liveRunnerId ?? '')
  const terminalSessionId = useChatField(chatId, (c) => c?.terminalSessionId ?? '')
  const phase = useChatField(chatId, (c) => c?.phase ?? 'dormant')
  return { known, liveRunnerId, terminalSessionId, phase }
}

function isUnready(entities: EntityState, hostId: string, chatId: string): boolean {
  const state = entityOf(entities, 'thread', hostId, chatId)?.state
  return state === PENDING || state === 'failed'
}

function resumeIdleChat(wsId: string, chatId: string, providerName: string) {
  const chat = readSelect((s) => selectAgentChat(s, chatId))
  const cannotResume = !chat || chat.liveRunnerId || isConnecting(chat.phase)
  if (cannotResume) return
  void resumeChat(wsId, chatId).catch((err: unknown) =>
    toastSpawnFailure(err, providerName, 'resume'),
  )
}

export function usePaneAttachment({
  wsId,
  hostId,
  chatId,
  providerName,
  presentation,
  promptReplacing,
}: PaneAttachmentInputs) {
  const offline = hostIsUnreachable(useHostDotState(hostId))
  const { known, liveRunnerId, terminalSessionId, phase } = useAttachedChat(chatId)
  const unready = useStore(entityStore, (s) => isUnready(s, hostId, chatId))
  const attachment = attachmentOf(
    known && !unready ? { liveRunnerId, phase, terminalSessionId } : null,
    providerName,
  )
  const chatSide = presentation !== 'terminal' && !promptReplacing
  const revival: ComposerRevival | undefined =
    chatSide && attachment.state === REVIVING
      ? { state: REVIVING, message: attachment.message }
      : undefined
  const connecting = chatSide && isConnecting(phase) ? `Connecting to ${providerName}…` : undefined

  const startSession = useCallback(() => {
    if (hostIsUnreachable(hostStatusOf(hostId))) return
    if (isUnready(entityStore.getState(), hostId, chatId)) return
    resumeIdleChat(wsId, chatId, providerName)
  }, [hostId, wsId, chatId, providerName])

  return {
    known,
    liveRunnerId,
    attachment,
    revival,
    connecting,
    canSend: !offline && attachment.state !== PENDING,
    offline,
    startSession,
  }
}
