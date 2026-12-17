import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import type { CSSProperties, KeyboardEvent, ReactNode } from 'react'
import { useDraftSendingStore } from '@/components/layout/draft-thread'
import { DndScope } from '@/features/agent/chat/dnd-scope'
import { resolveChatProjectId } from '@/features/panes/lib/chat-project'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resumeChat } from '@/features/agent/api/agent-chat-commands'
import { offeredCompact } from '@/features/agent/chat/lib/offered-compact'
import { offeredStopShell } from '@/features/agent/chat/lib/offered-stop-shell'
import { toastSpawnFailure } from '@/features/agent/lib/spawn-error'
import { declaredModel } from '@/features/agent/lib/staged-selection'
import type { RowActions } from '@/features/agent/transcript/rows/transcript-row'
import type { AgentTerminalAnswer } from '@/features/agent/api/agent-chat-reads'
import type { AgentProvider, PromptMoment } from '@/features/agent/api/agent-providers-api'
import { OFFLINE_SEND_REASON } from '@/features/agent/composer/lib/composer-state'
import {
  ComposerSlashPicker,
  type PickerItem,
} from '@/features/agent/composer/composer-slash-picker'
import { useChatPlace } from '@/features/tabs/hooks/use-chat-thread-header-model'
import { ComposerStashPicker } from '@/features/agent/composer/composer-stash-picker'
import type {
  CaretEdges,
  ComposerShape,
} from '@/features/agent/composer/plate/chat-markdown-editor'
import { ChatMarkdownAssetProvider } from '@/features/agent/composer/plate/attachments/chat-markdown-asset-provider'
import { ViewSwitch } from '@/features/agent/controls/view-switch'
import { IS_MOBILE } from '@/utils/platform'
import { ChatViewSwitch } from '@/features/agent/controls/chat-view-switch'
import { SelectionCluster } from '@/features/agent/controls/selection-cluster'
import { AgentTranscript } from '@/features/agent/transcript/agent-transcript'
import type { AgentEmptyDocumentHandle } from '@/features/agent/chat/agent-empty-document'
import { useNewThreadGreeting } from '@/features/agent/hooks/use-new-thread-greeting'
import { handleComposerKey } from '@/features/agent/chat/lib/composer-keys'
import { useChatSend } from '@/features/agent/chat/use-chat-send'
import { ChatDock } from '@/features/agent/chat/chat-dock'
import { DockDissolve } from '@/features/agent/chat/dock-stack'
import { useChatOpenMark } from '@/features/agent/chat/use-chat-open-mark'
import { usePromptTakeBack } from '@/features/agent/chat/use-prompt-take-back'
import { useConfirmedModel } from '@/features/agent/chat/use-confirmed-model'
import { useComposerDraft } from '@/features/agent/chat/use-composer-draft'
import { ChatWorkingLine } from '@/features/agent/chat/chat-working-line'
import { promptTexts, useComposerFacts } from '@/features/agent/chat/use-composer-facts'
import { useDock } from '@/features/agent/chat/use-dock'
import { useChatFeed, useFeedError } from '@/features/agent/hooks/use-chat-feed'
import { useChatTelemetry } from '@/features/agent/hooks/use-chat-entity'
import {
  getScrollPosition,
  setScrollPosition,
} from '@/features/agent/hooks/lib/transcript-scroll-positions'
import { usePromptHistory } from '@/features/agent/hooks/use-prompt-history'
import type { ChatPresentation } from '@/features/settings/lib/chat-presentation'

import '@/features/agent/styles/agent-chat.css'
import { chatPromptToSend } from '@/features/agent/composer/plate/chat-prompt-send'

const NO_MOMENTS: readonly PromptMoment[] = []

interface AgentChatViewProps {
  wsId: string
  chatId: string
  providerId: string
  providers: AgentProvider[]
  onTerminalSurface?: boolean
  switchDisabled?: boolean
  live: boolean
  canSend: boolean
  offline?: boolean
  connecting?: string
  active: boolean
  visible: boolean
  isActivePane: boolean
  onOpenTerminal: () => void
  terminalWaiting?: boolean
  terminalWaitKind?: string
  terminalWaitAnswers?: AgentTerminalAnswer[]
  headerClearancePx?: number
  transcriptHeaderClearancePx?: number
  onBlankChange?: (blank: boolean) => void
  blankSignpost?: ReactNode
  provider: string
  model: string
  effort: string
  launchModel?: string
  selectionKnown?: boolean
  onSelectionChange: (provider: string, model: string, effort: string) => void
  presentation: ChatPresentation
  splitEnabled: boolean
  onSelectPresentation: (next: ChatPresentation) => void
}

export function AgentChatView(props: AgentChatViewProps) {
  const state = useChatState(props)
  const input = useChatInput(props, state)
  return <ChatSurface props={props} state={state} input={input} />
}

function useChatFeedState(chatId: string) {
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

function useChatDraft(props: AgentChatViewProps) {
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

function useProviderView(props: AgentChatViewProps, feed: ChatFeed) {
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

function useChatBlank(props: AgentChatViewProps, feed: ChatFeed, draft: ChatDraft) {
  const { onBlankChange, visible } = props
  const { facts } = feed
  const dock = useDock()
  const emptyDocRef = useRef<AgentEmptyDocumentHandle>(null)
  const greeting = useNewThreadGreeting({ isVisible: visible })
  const nothingYet = facts.empty && draft.prompts.queued === 0
  const blank = nothingYet && facts.status === 'live'
  const settling = nothingYet && facts.status === 'connecting'
  useEffect(() => onBlankChange?.(blank), [blank, onBlankChange])
  const noteArrival = () => {
    if (blank) dock.noteArrivalOrigin(emptyDocRef.current?.getHandleRect() ?? null)
  }
  return { blank, settling, dock, emptyDocRef, greeting, noteArrival }
}

function openChatIn(wsId: string) {
  return (target: string) =>
    windowPaneStore.getState().paneActions.openChat(target, {
      projectId: resolveChatProjectId(target, wsId) ?? undefined,
      workspaceId: wsId,
    })
}

function useRowActions(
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

function useChatState(props: AgentChatViewProps) {
  const feed = useChatFeedState(props.chatId)
  const draft = useChatDraft(props)
  const view = useProviderView(props, feed)
  const blank = useChatBlank(props, feed, draft)
  const actions = useRowActions(props, feed, draft, view)
  return { feed, draft, view, blank, actions }
}

function missingAgentNote(props: AgentChatViewProps) {
  const { selectionKnown = true, provider, providers } = props
  if (!selectionKnown || provider) return undefined
  if (providers.some((candidate) => candidate.connected && candidate.enabled))
    return 'This chat has no agent yet. Pick one, then send a message to start it.'
  return 'No agent is installed. Add one in Settings → Agents to start this chat.'
}

function enqueueDraft(
  props: AgentChatViewProps,
  draft: ChatDraft,
  noteArrival: () => void,
  text?: string,
) {
  const { composer, prompts, history } = draft
  const { provider, providerId, selectionKnown = true, model, effort, offline } = props
  const blocked = missingAgentNote(props) ?? (offline ? OFFLINE_SEND_REASON : undefined)
  if (blocked) return composer.setError(blocked)
  const result = prompts.send({
    text: chatPromptToSend(text ?? composer.read()),
    provider: provider === providerId ? '' : provider,
    model: selectionKnown ? model : undefined,
    effort: selectionKnown ? effort : undefined,
  })
  if (!result.ok) return composer.setError(result.error ?? '')
  noteArrival()
  composer.clear()
  composer.setError('')
  composer.slash.reset()
  history.reset()
}

function keyHandler(props: AgentChatViewProps, state: ChatState, parts: InputParts) {
  const { composer, history } = state.draft
  const bindings = {
    slash: parts.picker,
    history,
    canStop: state.feed.facts.working && props.live,
    stop: parts.stop,
    retract: parts.retract,
    stashOrRestore: composer.stashOrRestore,
    selectSlashItem: parts.selectSlashItem,
    send: parts.send,
    enterSends: !state.blank.blank,
    recall: composer.load,
  }
  return (
    event: KeyboardEvent<HTMLDivElement>,
    readMarkdown: () => string,
    caret: CaretEdges,
    shape: ComposerShape,
  ) => handleComposerKey(bindings, event, readMarkdown, caret, shape)
}

function useChatInput(props: AgentChatViewProps, state: ChatState) {
  const { wsId, chatId, live } = props
  const { composer, prompts } = state.draft
  const working = state.feed.facts.working
  const scope = useChatPlace(chatId).route?.name
  const send = (text?: string) => enqueueDraft(props, state.draft, state.blank.noteArrival, text)
  const { stop, retract } = usePromptTakeBack({
    wsId,
    chatId,
    working,
    putBackInComposer: composer.putBack,
    withdraw: prompts.withdraw,
    retract: prompts.retract,
  })
  const { mention, slash } = composer
  const picker = mention.open ? mention : slash
  const selectSlashItem = (item: PickerItem) =>
    mention.open
      ? composer.completeMention(mention.accept(item))
      : composer.completeCommand(slash.accept(item))
  const parts = { picker, stop, retract, selectSlashItem, send }
  return {
    ...parts,
    scope,
    pickerOpen: mention.open || slash.open,
    canStop: working ? live : prompts.sending,
    handleKeyDown: keyHandler(props, state, parts),
  }
}

type ChatFeed = ReturnType<typeof useChatFeedState>
type ChatDraft = ReturnType<typeof useChatDraft>
type ProviderView = ReturnType<typeof useProviderView>
type ChatState = ReturnType<typeof useChatState>
type ChatComposer = ChatDraft['composer']
type ChatInput = ReturnType<typeof useChatInput>

interface InputParts {
  picker: ChatComposer['mention'] | ChatComposer['slash']
  stop: () => void
  retract: () => boolean
  selectSlashItem: (item: PickerItem) => void
  send: (text?: string) => void
}

interface PartProps {
  props: AgentChatViewProps
  state: ChatState
  input: ChatInput
}

function selectionProps(props: AgentChatViewProps, state: ChatState) {
  const { wsId, chatId, providers, switchDisabled, onSelectionChange, onSelectPresentation } = props
  const view = state.view
  return {
    provider: view.effectiveProvider,
    providers,
    effort: view.effectiveEffort,
    reportedModel: view.reportedModel,
    switchDisabled,
    permission: { wsId, chatId, levels: view.provider?.permissionLevels },
    onSelectionChange,
    onSelectPresentation,
  }
}

function mobileViewSwitch(props: AgentChatViewProps, state: ChatState): ReactNode {
  const { provider } = state.view
  const offered = IS_MOBILE && props.presentation === 'chat' && provider?.hasTerminal !== false
  if (!offered) return null
  return (
    <ViewSwitch
      presentation={props.presentation}
      handoverBlocked={!provider?.hotswap && state.feed.facts.working}
      onSelect={props.onSelectPresentation}
    />
  )
}

function composerProps(props: AgentChatViewProps, state: ChatState, input: ChatInput) {
  const { facts } = state.feed
  const { composer, prompts } = state.draft
  const model = state.view.shownModel
  return {
    greeting: state.blank.greeting,
    editorRef: composer.editorRef,
    focused: props.active && props.visible && props.isActivePane,
    asks: facts.asks,
    providerLabel: state.view.providerLabel,
    live: props.canSend,
    offline: props.offline ?? false,
    working: facts.working,
    compacting: facts.compacting,
    sending: prompts.sending,
    locked: state.feed.handingOver,
    submitUnavailable: prompts.unsupported,
    terminalWait: props.terminalWaiting
      ? { kind: props.terminalWaitKind ?? '', answers: props.terminalWaitAnswers }
      : undefined,
    feedError: state.feed.unfollowed,
    canStop: input.canStop,
    slashOpen: input.picker.highlighted !== undefined,
    onShapeChange: composer.noteShape,
    onKeyDown: input.handleKeyDown,
    onSend: () => input.send(),
    onStop: input.stop,
    onOpenTerminal: props.onOpenTerminal,
    controls: (
      <>
        <SelectionCluster {...selectionProps(props, state)} model={model} />
        {mobileViewSwitch(props, state)}
      </>
    ),
    banner: props.blankSignpost,
    headerClearancePx: props.headerClearancePx ?? 0,
    documentRef: state.blank.emptyDocRef,
  }
}

function StashPickerView({ composer }: { composer: ChatComposer }) {
  if (!composer.stashPickerOpen) return null
  return (
    <ComposerStashPicker
      items={composer.stashes}
      onSelect={composer.restoreStash}
      onClose={composer.closeStashPicker}
    />
  )
}

function SlashPickerView({ composer, input }: { composer: ChatComposer; input: ChatInput }) {
  if (!input.pickerOpen) return null
  return (
    <ComposerSlashPicker
      variant={composer.mention.open ? 'files' : 'commands'}
      scope={input.scope}
      items={input.picker.items}
      selected={input.picker.selected}
      query={input.picker.query}
      total={composer.slash.total}
      onSelect={input.selectSlashItem}
    />
  )
}

function ChatTranscript({ props, state }: Omit<PartProps, 'input'>) {
  const { chatId, providers, active, visible, onOpenTerminal } = props
  const { dock } = state.blank
  return (
    <AgentTranscript
      chatId={chatId}
      providers={providers}
      status={state.feed.facts.status}
      working={state.feed.facts.working}
      tail={<ChatWorkingLine chatId={chatId} connecting={props.connecting} />}
      onOpenTerminal={onOpenTerminal}
      promptActions={state.actions.rowActions}
      dockHeight={dock.dockHeight}
      dockTop={dock.dockTop}
      visible={visible && active}
      initialScrollPosition={state.feed.initialScrollPosition}
      onScrollPositionChange={(position) => setScrollPosition(chatId, position)}
      headerClearancePx={props.transcriptHeaderClearancePx ?? 0}
    />
  )
}

function footerProps(props: AgentChatViewProps, state: ChatState) {
  return {
    ...selectionProps(props, state),
    model: state.view.shownModel,
    telemetry: state.feed.telemetry,
    compacting: state.feed.facts.compacting,
    onCompact: state.actions.onCompact,
    viewSwitch: mobileViewSwitch(props, state),
  }
}

function DockPart({ props, state, input, surface }: PartProps & { surface: HTMLElement | null }) {
  return (
    <ChatDock
      wsId={props.wsId}
      chatId={props.chatId}
      blank={state.blank.blank}
      dockRef={state.blank.dock.dockRef}
      plan={state.feed.facts.plan}
      providers={props.providers}
      failureActions={state.actions.rowActions}
      onStopShell={state.actions.onStopShell}
      onEditPrompt={state.draft.editPrompt}
      pickers={
        <>
          <StashPickerView composer={state.draft.composer} />
          <SlashPickerView composer={state.draft.composer} input={input} />
        </>
      }
      note={props.providerId ? undefined : missingAgentNote(props)}
      error={state.draft.composer.error}
      composer={{ ...composerProps(props, state, input), surface }}
      footer={footerProps(props, state)}
    />
  )
}

function ChatBody({ props, state, input, surface }: PartProps & { surface: HTMLElement | null }) {
  const { blank, settling } = state.blank
  const { composer } = state.draft
  return (
    <>
      {!blank && <ChatTranscript props={props} state={state} />}
      {!blank && !settling && <DockDissolve />}
      {blank && composer.stashPickerOpen && (
        <div className="blank-picker">
          <StashPickerView composer={composer} />
        </div>
      )}
      {blank && input.pickerOpen && (
        <div className="blank-picker">
          <SlashPickerView composer={composer} input={input} />
        </div>
      )}
      {!settling && <DockPart props={props} state={state} input={input} surface={surface} />}
    </>
  )
}

function surfaceStyle(props: AgentChatViewProps, dock: ReturnType<typeof useDock>) {
  return {
    '--agent-header-clearance': `${props.headerClearancePx ?? 0}px`,
    '--agent-transcript-header-clearance': `${props.transcriptHeaderClearancePx ?? 0}px`,
    '--agent-dock-h': `${Math.round(dock.dockHeight)}px`,
    '--agent-scrollbar-w': `${dock.scrollbarWidth}px`,
  } as CSSProperties
}

function ChatSurface({ props, state, input }: PartProps) {
  const [surface, setSurface] = useState<HTMLElement | null>(null)
  const { provider } = state.view
  return (
    <DndScope>
      <ChatMarkdownAssetProvider wsId={props.wsId}>
        <section
          ref={setSurface}
          className="agent-chat chat"
          aria-label="Agent chat"
          style={surfaceStyle(props, state.blank.dock)}
        >
          <ChatViewSwitch
            presentation={props.presentation}
            splitEnabled={props.splitEnabled && provider?.hotswap === true}
            handoverBlocked={!provider?.hotswap && state.feed.facts.working}
            hasTerminal={provider?.hasTerminal !== false}
            onSelect={props.onSelectPresentation}
          />
          <ChatBody props={props} state={state} input={input} surface={surface} />
        </section>
      </ChatMarkdownAssetProvider>
    </DndScope>
  )
}
