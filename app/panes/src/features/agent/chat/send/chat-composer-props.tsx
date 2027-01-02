import type { ReactNode } from 'react'
import { isPhone } from '@/lib/shell/platform'
import { ViewSwitch } from '@/features/agent/controls/view-switch'
import { SelectionCluster } from '@/features/agent/controls/provider/selection-cluster'
import { takesMidTurn } from '@/features/agent/stores/sending/sending'
import type { AgentChatViewProps } from '@/features/agent/chat/view/agent-chat-view-props'
import type { ChatInput } from '@/features/agent/chat/input/chat-input'
import type { ChatState } from '@/features/agent/chat/chat-state'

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

function touchViewSwitch(props: AgentChatViewProps, state: ChatState): ReactNode {
  const { provider } = state.view
  const offered = isPhone() && props.presentation !== 'split' && provider?.hasTerminal !== false
  if (!offered) return null
  return (
    <ViewSwitch
      presentation={props.presentation}
      handoverBlocked={!provider?.hotswap && state.feed.facts.working}
      onSelect={props.onSelectPresentation}
    />
  )
}

function terminalWaitOf(props: AgentChatViewProps) {
  if (!props.terminalWaiting) return undefined
  return { kind: props.terminalWaitKind ?? '', answers: props.terminalWaitAnswers }
}

export function composerProps(props: AgentChatViewProps, state: ChatState, input: ChatInput) {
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
    takesMidTurn: takesMidTurn(state.view.provider?.promptAcceptsDuring ?? []),
    compacting: facts.compacting,
    sending: prompts.sending,
    locked: state.feed.handingOver,
    submitUnavailable: prompts.unsupported,
    terminalWait: terminalWaitOf(props),
    feedError: state.feed.unfollowed,
    canStop: input.canStop,
    slashOpen: input.picker.highlighted !== undefined,
    onShapeChange: composer.noteShape,
    onKeyDown: input.handleKeyDown,
    onMentionThread: composer.mentionThread,
    onRestoreStash: composer.stashes.length > 0 ? composer.openStashes : undefined,
    onSend: () => input.send(),
    onStop: input.stop,
    onOpenTerminal: props.onOpenTerminal,
    controls: props.terminalFoot ? undefined : (
      <>
        <SelectionCluster {...selectionProps(props, state)} model={model} />
        {touchViewSwitch(props, state)}
      </>
    ),
    banner: props.blankSignpost,
    headerClearancePx: props.headerClearancePx ?? 0,
    documentRef: state.blank.emptyDocRef,
  }
}

export function footerProps(props: AgentChatViewProps, state: ChatState, place?: string) {
  return {
    ...selectionProps(props, state),
    model: state.view.shownModel,
    telemetry: state.feed.telemetry,
    compacting: state.feed.facts.compacting,
    onCompact: state.actions.onCompact,
    viewSwitch: touchViewSwitch(props, state),
    place,
  }
}
