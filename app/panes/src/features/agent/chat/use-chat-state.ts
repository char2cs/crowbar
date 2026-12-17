import { useCallback, useMemo, useRef, useState } from 'react'
import { useDraftSendingStore } from '@/components/layout/draft-thread'
import { resolveChatProjectId } from '@/features/panes/lib/chat-project'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resumeChat } from '@/features/agent/api/agent-chat-commands'
import { offeredCompact } from '@/features/agent/chat/lib/offered-compact'
import { offeredStopShell } from '@/features/agent/chat/lib/offered-stop-shell'
import { toastSpawnFailure } from '@/features/agent/lib/spawn-error'
import { declaredModel } from '@/features/agent/lib/staged-selection'
import type { RowActions } from '@/features/agent/transcript/rows/transcript-row'
import type { PromptMoment } from '@/features/agent/api/agent-providers-api'
import type { AgentEmptyDocumentHandle } from '@/features/agent/chat/agent-empty-document'
import { useNewThreadGreeting } from '@/features/agent/hooks/use-new-thread-greeting'
import { useChatSend } from '@/features/agent/chat/use-chat-send'
import type { AgentChatViewProps } from '@/features/agent/chat/chat-view-props'
import { useChatOpenMark } from '@/features/agent/chat/use-chat-open-mark'
import { useConfirmedModel } from '@/features/agent/chat/use-confirmed-model'
import { useComposerDraft } from '@/features/agent/chat/use-composer-draft'
import {
  isBlankChat,
  promptTexts,
  useComposerFacts,
} from '@/features/agent/chat/use-composer-facts'
import { useDock } from '@/features/agent/chat/use-dock'
import { useChatFeed, useFeedError } from '@/features/agent/hooks/use-chat-feed'
import { useChatTelemetry } from '@/features/agent/hooks/use-chat-entity'
import { getScrollPosition } from '@/features/agent/hooks/lib/transcript-scroll-positions'
import { usePromptHistory } from '@/features/agent/hooks/use-prompt-history'

const NO_MOMENTS: readonly PromptMoment[] = []

export function useChatFeedState(chatId: string) {
  useChatFeed(chatId)
  const facts = useComposerFacts(chatId)
  const feedError = useFeedError(chatId)
  const handingOver = useDraftSendingStore((s) => s[chatId] ?? false)
  const telemetry = useChatTelemetry(chatId)
  const [initialScrollPosition] = useState(() => getScrollPosition(chatId))
  useChatOpenMark(facts.status !== undefined && facts.status !== 'connecting')
  const unfollowed =
    facts.status === 'error'
      ? feedError || 'Couldn’t reach this chat. Crowbar keeps trying.'
      : undefined
  return { facts, unfollowed, handingOver, telemetry, initialScrollPosition }
}

export function useChatDraft(props: AgentChatViewProps) {
  const { wsId, chatId, providerId, providers, active, visible } = props
  const readPrompts = useCallback(() => promptTexts(chatId), [chatId])
  const history = usePromptHistory(readPrompts)
  const catalogActive = active && visible
  const composer = useComposerDraft({ wsId, chatId, providerId, catalogActive, history })
  const { load, setError } = composer
  const { reset: resetHistory } = history
  const editPrompt = useCallback(
    (text: string) => {
      load(text)
      setError('')
      resetHistory()
    },
    [load, setError, resetHistory],
  )
  const acceptsDuring =
    providers.find((candidate) => candidate.id === providerId)?.promptAcceptsDuring ?? NO_MOMENTS
  const prompts = useChatSend(wsId, chatId, acceptsDuring, editPrompt)
  return { history, composer, editPrompt, prompts }
}

export function useProviderView(props: AgentChatViewProps, feed: ChatFeed) {
  const { chatId, providerId, providers, live, model, effort, launchModel = '' } = props
  const confirmedModel = useConfirmedModel(`${chatId}:${providerId}`, live, launchModel)
  const provider = providers.find((candidate) => candidate.id === providerId)
  const effectiveProvider = providers.find((candidate) => candidate.id === props.provider)
  const reportedModel = feed.telemetry?.model?.displayName || feed.telemetry?.model?.id || ''
  return {
    provider,
    providerLabel: provider?.displayName ?? providerId,
    effectiveProvider,
    effectiveEffort: effort || feed.facts.latestEffort,
    reportedModel,
    shownModel: declaredModel(effectiveProvider, model) || (reportedModel ? '' : confirmedModel),
  }
}

export function useChatBlank(props: AgentChatViewProps, feed: ChatFeed, draft: ChatDraft) {
  const { visible } = props
  const { facts } = feed
  const dock = useDock()
  const emptyDocRef = useRef<AgentEmptyDocumentHandle>(null)
  const greeting = useNewThreadGreeting({ isVisible: visible })
  const nothingYet = facts.empty && draft.prompts.queued === 0
  const blank = isBlankChat(facts, draft.prompts.queued)
  const settling = nothingYet && facts.status === 'connecting'
  const noteArrival = () => {
    if (blank) dock.noteArrivalOrigin(emptyDocRef.current?.getHandleRect() ?? null)
  }
  return { blank, settling, dock, emptyDocRef, greeting, noteArrival }
}

export function openChatIn(wsId: string) {
  return (target: string) =>
    windowPaneStore.getState().paneActions.openChat(target, {
      projectId: resolveChatProjectId(target, wsId) ?? undefined,
      workspaceId: wsId,
    })
}

export function useRowActions(
  props: AgentChatViewProps,
  feed: ChatFeed,
  draft: ChatDraft,
  view: ProviderView,
) {
  const { wsId, chatId, live, onOpenTerminal, onTerminalSurface } = props
  const { provider, providerLabel } = view
  const { working, compacting } = feed.facts
  const actions = draft.prompts.actions
  const idle = !!provider?.compaction && live && !compacting && !working && !onTerminalSurface
  const onStopShell = useMemo(
    () => offeredStopShell(wsId, chatId, !!provider?.shellStop && live && !onTerminalSurface),
    [wsId, chatId, provider?.shellStop, live, onTerminalSurface],
  )
  const onCompact = useMemo(() => offeredCompact(wsId, chatId, idle), [wsId, chatId, idle])
  const rowActions = useMemo<RowActions>(
    () => ({
      ...actions,
      openTerminal: onOpenTerminal,
      compact: onCompact,
      openChat: openChatIn(wsId),
      newConversation: () =>
        void resumeChat(wsId, chatId).catch((err: unknown) =>
          toastSpawnFailure(err, providerLabel, 'start'),
        ),
    }),
    [actions, wsId, chatId, onOpenTerminal, onCompact, providerLabel],
  )
  return { rowActions, onCompact, onStopShell }
}

export function useChatState(props: AgentChatViewProps) {
  const feed = useChatFeedState(props.chatId)
  const draft = useChatDraft(props)
  const view = useProviderView(props, feed)
  const blank = useChatBlank(props, feed, draft)
  const actions = useRowActions(props, feed, draft, view)
  return { feed, draft, view, blank, actions }
}

export type ChatFeed = ReturnType<typeof useChatFeedState>
export type ChatDraft = ReturnType<typeof useChatDraft>
export type ProviderView = ReturnType<typeof useProviderView>
export type ChatState = ReturnType<typeof useChatState>
export type ChatComposer = ChatDraft['composer']
