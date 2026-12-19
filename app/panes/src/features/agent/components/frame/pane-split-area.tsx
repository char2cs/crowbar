import type { CSSProperties, ReactNode } from 'react'
import { AgentChatView } from '@/features/agent/chat/view/agent-chat-view'
import type { AgentChatViewProps } from '@/features/agent/chat/view/agent-chat-view-props'

import { AgentTerminalSurface } from '@/features/agent/terminal/agent-terminal-surface'
import type { AgentChatPaneBodyProps } from '@/features/agent/components/pane/agent-chat-pane-body-props'
import type { PaneActions } from '@/features/agent/components/state/pane-actions'
import type { PaneState } from '@/features/agent/components/state/pane-state'
import { ATTACHED, CHAT_VIEW, TERMINAL_VIEW } from '@/features/agent/components/state/pane-views'
import {
  SPLIT_MIN_HALF_PX,
  SPLIT_MIN_STACKED_PX,
<<<<<<< HEAD:app/panes/src/features/agent/components/pane-split-area.tsx
} from '@/features/agent/hooks/chat/use-chat-presentation'
import { PaneSash } from '@/features/panes/components/split/pane-sash'
import { CHROME_ROW_HEIGHT_PX } from '@/lib/bridge/chrome-metrics'
import { cn } from '@/lib/styling/class-names'
=======
} from '@/features/agent/hooks/chat/use-chat-presentation'
import { PaneSash } from '@/features/panes/components/split/pane-sash'
import { CHROME_ROW_HEIGHT_PX } from '@/lib/bridge/chrome-metrics'
import { cn } from '@/lib/styling/class-names'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/components/frame/pane-split-area.tsx

interface PaneSplitAreaProps {
  props: AgentChatPaneBodyProps
  state: PaneState
  actions: PaneActions
  signpost: ReactNode | undefined
}

const COMPACT_CLEARANCE_PX = 8
const CHAT_BLUR_ZONE_PX = CHROME_ROW_HEIGHT_PX + 56

function identityProps({ props, state, actions }: PaneSplitAreaProps) {
  const { fields, attach, view } = state
  return {
    wsId: props.wsId,
    chatId: state.shownChatId,
    providerId: fields.activeProviderId,
    providers: state.providers,
    switchDisabled: actions.switchBlocked,
    live: attach.attachment.state === ATTACHED || state.outbox.deliveryPending,
    canSend: attach.canSend,
    offline: attach.offline,
    connecting: state.revivingBannerShown ? undefined : attach.connecting,
    active: view.presentation === CHAT_VIEW || view.splitting,
    visible: state.viewVisible,
    isActivePane: props.isActivePane,
    onOpenTerminal: actions.escort.openTerminal,
    terminalWaiting: state.waiting,
    terminalWaitKind: fields.waitKind ?? '',
    terminalWaitAnswers: fields.waitAnswers,
  }
}

function selectionProps({ props, state, actions, signpost }: PaneSplitAreaProps) {
  const { fields, attach, view } = state
  const below = props.belowOverlayHeader
  return {
    headerClearancePx: below ? CHROME_ROW_HEIGHT_PX + COMPACT_CLEARANCE_PX : COMPACT_CLEARANCE_PX,
    transcriptHeaderClearancePx: below ? CHAT_BLUR_ZONE_PX : 0,
    blankSignpost: signpost,
    presentation: view.presentation,
    splitEnabled: view.splitEnabled,
    onSelectPresentation: actions.escort.chooseSurface,
    onTerminalSurface: fields.onTerminalSurface,
    provider: actions.effective.providerId,
    model: actions.effective.model,
    effort: actions.effective.effort,
    launchModel: fields.launchModel,
    selectionKnown: attach.known,
    onSelectionChange: actions.stageSelection,
  }
}

function chatViewProps(model: PaneSplitAreaProps): AgentChatViewProps {
  return { ...identityProps(model), ...selectionProps(model) }
}

function surfaceStyle({ chatZoom, view }: PaneState): CSSProperties {
  if (!view.splitting) return { zoom: chatZoom }
  return { zoom: chatZoom, flexBasis: `${view.splitSizes[0]}%` }
}

function PaneChatSurface(model: PaneSplitAreaProps) {
  const { state } = model
  const { view } = state
  const splitting = view.splitting
  return (
    <div
      ref={state.refs.chatSurface}
      data-testid="agent-chat-surface"
      data-presented={splitting ? undefined : String(view.presentation === CHAT_VIEW)}
      data-surface-focused={splitting ? String(view.splitFocus === CHAT_VIEW) : undefined}
      onFocusCapture={splitting ? () => view.setSplitFocus(CHAT_VIEW) : undefined}
      className={
        splitting
          ? 'relative min-h-0 min-w-0 shrink grow-0'
          : cn('h-full', view.presentation !== CHAT_VIEW && 'hidden')
      }
      style={surfaceStyle(state)}
    >
      {state.opened && (
        <AgentChatView key={`${model.props.wsId}:${state.shownChatId}`} {...chatViewProps(model)} />
      )}
    </div>
  )
}

function PaneTerminalSlot({ props, state, actions }: Omit<PaneSplitAreaProps, 'signpost'>) {
  const { view, attach, fields, refs } = state
  const stackedSplit = view.splitting && view.splitStacked
  return (
    <AgentTerminalSurface
      ref={refs.terminalSurface}
      wsId={props.wsId}
      chatId={state.shownChatId}
      paneId={props.paneId}
      attachment={attach.attachment}
      presentation={view.presentation}
      splitting={view.splitting}
      focused={view.splitFocus === TERMINAL_VIEW}
      basis={view.splitSizes[1]}
      isActivePane={props.isActivePane}
      isVisible={props.isVisible}
      gridSlack={state.gridSlack}
      providers={state.providers}
      activeProviderId={fields.activeProviderId}
      switchDisabled={actions.switchBlocked}
      splitEnabled={view.splitEnabled}
      working={fields.working}
      onSwitchProvider={actions.handleSwitch}
      onSelectPresentation={actions.escort.chooseSurface}
      onTakeFocus={() => view.setSplitFocus(TERMINAL_VIEW)}
      onDeadSpaceMouseDown={actions.focusFromSplitEmptySpace}
      terminalRef={refs.terminalApi}
      onStartSession={attach.startSession}
      offline={attach.offline}
      headerClearancePx={props.belowOverlayHeader && !stackedSplit ? CHROME_ROW_HEIGHT_PX : 0}
    />
  )
}

export function PaneSplitArea({ props, state, actions, signpost }: PaneSplitAreaProps) {
  const { view, refs } = state
  const flow = view.splitStacked ? 'flex flex-col' : 'flex flex-row'
  return (
    <div
      ref={view.splitContainerRef}
      className={cn('relative min-h-0 flex-1', view.splitting && flow)}
    >
      <PaneChatSurface props={props} state={state} actions={actions} signpost={signpost} />
      {view.splitting && (
        <PaneSash
          direction={view.splitStacked ? 'vertical' : 'horizontal'}
          sizes={view.splitSizes}
          containerRef={view.splitContainerRef}
          firstPaneRef={refs.chatSurface}
          secondPaneRef={refs.terminalSurface}
          onResizeCommit={view.setSplitSizes}
          minPx={view.splitStacked ? SPLIT_MIN_STACKED_PX : SPLIT_MIN_HALF_PX}
        />
      )}
      <PaneTerminalSlot props={props} state={state} actions={actions} />
    </div>
  )
}
