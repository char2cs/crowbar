import { useState, type CSSProperties, type ReactNode } from 'react'
import { AgentChatView } from '@/features/agent/chat/view/agent-chat-view'
import type { AgentChatViewProps } from '@/features/agent/chat/view/agent-chat-view-props'

import { AgentTerminalSurface } from '@/features/agent/terminal/agent-terminal-surface'
import type { AgentChatPaneBodyProps } from '@/features/agent/pane/agent-chat-pane-body-props'
import type { PaneActions } from '@/features/agent/pane/state/pane-actions'
import type { PaneState } from '@/features/agent/pane/state/pane-state'
import { ATTACHED, CHAT_VIEW, TERMINAL_VIEW } from '@/features/agent/pane/state/pane-views'
import {
  SPLIT_MIN_HALF_PX,
  SPLIT_MIN_STACKED_PX,
} from '@/features/agent/hooks/chat/use-chat-presentation'
import { PaneSash } from '@/features/panes/components/split/pane-sash'
import { CHROME_ROW_HEIGHT_PX } from '@/lib/shell/chrome-metrics'
import { cn } from '@/lib/styling/class-names'

interface PaneSplitAreaProps {
  props: AgentChatPaneBodyProps
  state: PaneState
  actions: PaneActions
  signpost: ReactNode | undefined
  threadBlocked: boolean
}

type ChatSurfaceProps = PaneSplitAreaProps & { terminalFoot: HTMLElement | null }

function pickUnderTerminal({ state, actions }: PaneSplitAreaProps) {
  return (providerId: string, model: string, effort: string) => {
    actions.stageSelection(providerId, model, effort)
    if (providerId !== state.fields.activeProviderId) void actions.handleSwitch(providerId)
  }
}

const COMPACT_CLEARANCE_PX = 8
const BLUR_BELOW_CHROME_PX = 56
const CHAT_BLUR_ZONE_PX = CHROME_ROW_HEIGHT_PX + BLUR_BELOW_CHROME_PX

function identityProps({ props, state, actions, threadBlocked }: PaneSplitAreaProps) {
  const { fields, attach, view } = state
  return {
    wsId: props.wsId,
    chatId: state.shownChatId,
    providerId: fields.activeProviderId,
    providers: state.providers,
    switchDisabled: actions.switchBlocked,
    live: attach.attachment.state === ATTACHED || state.prompts.deliveryPending,
    canSend: attach.canSend && !threadBlocked,
    threadBlocked,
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

function selectionProps(model: ChatSurfaceProps) {
  const { props, state, actions, signpost, terminalFoot } = model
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
    onSelectionChange: terminalFoot ? pickUnderTerminal(model) : actions.stageSelection,
    terminalFoot,
  }
}

function chatViewProps(model: ChatSurfaceProps): AgentChatViewProps {
  return { ...identityProps(model), ...selectionProps(model) }
}

function surfaceStyle({ chatZoom, view }: PaneState): CSSProperties {
  if (!view.splitting) return { zoom: chatZoom }
  return { zoom: chatZoom, flexBasis: `${view.splitSizes[0]}%` }
}

function PaneChatSurface(model: ChatSurfaceProps) {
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

type TerminalSlotProps = Pick<PaneSplitAreaProps, 'props' | 'state' | 'actions'> & {
  footRef: (slot: HTMLDivElement | null) => void
}

function PaneTerminalSlot({ props, state, actions, footRef }: TerminalSlotProps) {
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
      footRef={footRef}
      footZoom={state.chatZoom}
      headerClearancePx={props.belowOverlayHeader && !stackedSplit ? CHROME_ROW_HEIGHT_PX : 0}
    />
  )
}

export function PaneSplitArea(model: PaneSplitAreaProps) {
  const { props, state, actions } = model
  const { view, refs } = state
  const [terminalFoot, setTerminalFoot] = useState<HTMLDivElement | null>(null)
  const flow = view.splitStacked ? 'flex flex-col' : 'flex flex-row'
  return (
    <div
      ref={view.splitContainerRef}
      className={cn('relative min-h-0 flex-1', view.splitting && flow)}
    >
      <PaneChatSurface {...model} terminalFoot={terminalFoot} />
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
      <PaneTerminalSlot props={props} state={state} actions={actions} footRef={setTerminalFoot} />
    </div>
  )
}
