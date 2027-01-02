import type { ChatDraft } from '@/features/agent/chat/input/chat-draft'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { finishUnsentFiles } from '@/components/layout/draft/draft-thread'
import { openDraftFiles, useDraftFiles } from '@/features/agent/composer/draft/persist/draft-file'
import { useDraftSendingStore } from '@/features/agent/lib/chat/draft-chat'
import { isPhone } from '@/lib/shell/platform'
import { openThread } from '@/features/window/lib/open-thread'
import { resumeChat } from '@/features/agent/api/chat/agent-chat-commands'
import { offeredCompact } from '@/features/agent/chat/keyboard/offered-compact'
import { offeredStopShell } from '@/features/agent/chat/keyboard/offered-stop-shell'
import { toastSpawnFailure } from '@/features/agent/lib/chat/spawn-error'
import { declaredModel } from '@/features/agent/lib/selection/staged-selection'
import type { RowActions } from '@/features/agent/transcript/rows/row-actions'
import type { AgentEmptyDocumentHandle } from '@/features/agent/chat/empty/agent-empty-document-handle'
import { useNewThreadGreeting } from '@/features/agent/hooks/pane/use-new-thread-greeting'
import { useChatSend } from '@/features/agent/chat/send/use-chat-send'
import type { AgentChatViewProps } from '@/features/agent/chat/view/agent-chat-view-props'
import { useChatOpenMark } from '@/features/agent/chat/use-chat-open-mark'
import { useConfirmedModel } from '@/features/agent/chat/send/use-confirmed-model'
import { useComposerDraft } from '@/features/agent/chat/input/use-composer-draft'
import { useBlankPlace } from '@/features/agent/chat/use-blank-place'
import { promptTextsMemo, useComposerFacts } from '@/features/agent/chat/input/use-composer-facts'
import { useDock } from '@/features/agent/chat/dock/use-dock'
import {
  useChatFeed,
  useFeedError,
  type useFeedStatus,
} from '@/features/agent/hooks/chat/use-chat-feed'
import { useChatTelemetry } from '@/features/agent/hooks/chat/use-chat-entity'
import { getScrollPosition } from '@/features/agent/stores/chat-store'
import { usePromptHistory } from '@/features/agent/hooks/prompt-assist/use-prompt-history'

function useUnsentFiles(chatId: string, status: ReturnType<typeof useFeedStatus> | 'offline') {
  useEffect(() => void openDraftFiles(chatId), [chatId])
  useEffect(() => {
    if (status === 'live') void finishUnsentFiles(chatId)
  }, [chatId, status])
  return useDraftFiles(chatId)
}

function unfollowedReason(facts: ComposerFacts, feedError: string | undefined) {
  if (facts.status !== 'error') return undefined
  if (facts.empty && isPhone()) return 'This chat isn’t loaded yet.'
  return feedError || 'Couldn’t reach this chat. Crowbar keeps trying.'
}

function useChatFeedState({ chatId, offline = false }: AgentChatViewProps) {
  useChatFeed(chatId)
  const facts = useComposerFacts(chatId)
  const feedError = useFeedError(chatId)
  const handingOver = useDraftSendingStore((s) => s[chatId] ?? false)
  const telemetry = useChatTelemetry(chatId)
  const [initialScrollPosition] = useState(() => getScrollPosition(chatId))
  useChatOpenMark(facts.status)
  const unsentFiles = useUnsentFiles(chatId, offline ? 'offline' : facts.status)
  const unfollowed = unfollowedReason(facts, feedError)
  return { facts, unfollowed, handingOver, unsentFiles, telemetry, initialScrollPosition }
}

export function useChatDraft(props: AgentChatViewProps) {
  const { wsId, chatId, providerId, active, visible } = props
  const [promptTexts] = useState(promptTextsMemo)
  const readPrompts = useCallback(() => promptTexts(chatId), [chatId, promptTexts])
  const history = usePromptHistory(readPrompts)
  const catalogActive = active && visible
  const composer = useComposerDraft({ wsId, chatId, providerId, catalogActive, history })
  const { editInstead, setError } = composer
  const { reset: resetHistory } = history
  const editPrompt = useCallback(
    (text: string) => {
      editInstead(text)
      setError('')
      resetHistory()
    },
    [editInstead, setError, resetHistory],
  )
  const prompts = useChatSend(wsId, chatId, editPrompt)
  return { history, composer, editPrompt, prompts }
}

function useProviderView(props: AgentChatViewProps, feed: ChatFeedState) {
  const { chatId, providerId, providers, live, model, effort, launchModel = '' } = props
  const confirmedModel = useConfirmedModel(`${chatId}:${providerId}`, live ? launchModel : null)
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

function useChatBlank(props: AgentChatViewProps, feed: ChatFeedState, draft: ChatDraft) {
  const { visible } = props
  const { facts } = feed
  const dock = useDock()
  const emptyDocRef = useRef<AgentEmptyDocumentHandle>(null)
  const greeting = useNewThreadGreeting({ isVisible: visible })
  const nothingYet = facts.empty && !draft.prompts.isUnsettled
  const unborn = !!props.threadBlocked && nothingYet
  const empty = useBlankPlace(props.chatId, { status: facts.status, nothingYet })
  const blank = unborn || empty
  const noteArrival = () => {
    if (blank) dock.noteArrivalOrigin(emptyDocRef.current?.getHandleRect() ?? null)
  }
  return { blank, dock, emptyDocRef, greeting, noteArrival }
}

function useRowActions(
  props: AgentChatViewProps,
  feed: ChatFeedState,
  draft: ChatDraft,
  view: ProviderView,
) {
  const { wsId, chatId, live, onOpenTerminal, onTerminalSurface } = props
  const { provider, providerLabel } = view
  const { working, compacting } = feed.facts
  const actions = draft.prompts.actions
  const idle = !!provider?.compaction && live && !compacting && !working && !onTerminalSurface
  const shellStopOffered = !!provider?.shellStop && live && !onTerminalSurface
  const onStopShell = useMemo(
    () => offeredStopShell(wsId, chatId, shellStopOffered ? 'offered' : 'withheld'),
    [wsId, chatId, shellStopOffered],
  )
  const onCompact = useMemo(
    () => offeredCompact(wsId, chatId, idle ? 'offered' : 'withheld'),
    [wsId, chatId, idle],
  )
  const rowActions = useMemo<RowActions>(
    () => ({
      ...actions,
      openTerminal: onOpenTerminal,
      compact: onCompact,
      openChat: (target) => openThread(target, wsId),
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
  const feed = useChatFeedState(props)
  const draft = useChatDraft(props)
  const view = useProviderView(props, feed)
  const blank = useChatBlank(props, feed, draft)
  const actions = useRowActions(props, feed, draft, view)
  return { feed, draft, view, blank, actions }
}

type ChatFeedState = ReturnType<typeof useChatFeedState>
type ComposerFacts = ReturnType<typeof useComposerFacts>
type ProviderView = ReturnType<typeof useProviderView>
