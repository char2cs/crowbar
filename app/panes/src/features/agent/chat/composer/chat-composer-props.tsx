import type { ReactNode } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/chat/chat-composer-props.tsx
import { ViewSwitch } from '@/features/agent/controls/view/view-switch'
import { SelectionCluster } from '@/features/agent/controls/provider/selection-cluster'
import { IS_MOBILE } from '@/lib/bridge/platform'
import type { AgentChatViewProps } from '@/features/agent/chat/view/agent-chat-view-props'
import type { ChatInput } from '@/features/agent/chat/draft/chat-input'
import type { ChatState } from '@/features/agent/chat/state/chat-state'
=======
import { ViewSwitch } from '@/features/agent/controls/view/view-switch'
import { SelectionCluster } from '@/features/agent/controls/provider/selection-cluster'
import { IS_MOBILE } from '@/lib/bridge/platform'
import type { AgentChatViewProps } from '@/features/agent/chat/view/agent-chat-view-props'
import type { ChatInput } from '@/features/agent/chat/draft/chat-input'
import type { ChatState } from '@/features/agent/chat/state/chat-state'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/chat/composer/chat-composer-props.tsx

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

export function footerProps(props: AgentChatViewProps, state: ChatState) {
  return {
    ...selectionProps(props, state),
    model: state.view.shownModel,
    telemetry: state.feed.telemetry,
    compacting: state.feed.facts.compacting,
    onCompact: state.actions.onCompact,
    viewSwitch: mobileViewSwitch(props, state),
  }
}
