import { createPortal } from 'react-dom'
import type { CSSProperties, MouseEvent, Ref, RefObject } from 'react'
import { Button } from '@/components/ui/button/button'
import { FlickerSpinner } from '@/components/ui/spinner/flicker-spinner'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { ProviderSwitchDropdown } from '@/features/agent/pane/frame/provider-switch-dropdown'
import { useChatHeaderSlotElement } from '@/features/agent/hooks/pane/chat-header-slot'
import { ViewSwitch } from '@/features/agent/controls/view-switch'
import type { TerminalAttachment } from '@/features/agent/terminal/terminal-attachment'
import type { ChatPresentation } from '@/features/settings/lib/chat-presentation'
import { LazyXtermTerminal } from '@/features/terminal/components/lazy-xterm-terminal'
import type { TerminalFocusHandle } from '@/features/terminal/components/connection/terminal-focus-handle'
import { TerminalKeyBar } from '@/features/terminal/components/terminal-key-bar'
import { cn } from '@/lib/styling/class-names'
import { isPhone } from '@/lib/shell/platform'
import '@/features/agent/styles/terminal-foot.css'

interface AgentTerminalSurfaceProps {
  wsId: string
  chatId: string
  paneId: string
  attachment: TerminalAttachment
  presentation: ChatPresentation
  splitting: boolean
  focused: boolean
  basis: number
  isActivePane: boolean
  isVisible: boolean
  gridSlack: number
  providers: AgentProvider[]
  activeProviderId: string
  switchDisabled: boolean
  splitEnabled: boolean
  working?: boolean
  onSwitchProvider: (providerId: string) => void
  onSelectPresentation: (next: ChatPresentation) => void
  onTakeFocus: () => void
  onDeadSpaceMouseDown: (event: MouseEvent<HTMLDivElement>) => void
  terminalRef: RefObject<TerminalFocusHandle | null>
  onStartSession: () => void
  offline: boolean
  headerClearancePx: number
  footRef?: Ref<HTMLDivElement>
  footZoom?: number
  ref?: Ref<HTMLDivElement>
}

const TERMINAL = 'terminal'
const CHAT = 'chat'
const ATTACHED = 'attached'
const CENTERED = 'flex h-full w-full flex-col items-center justify-center gap-3 p-6'
const SURFACE = 'flex flex-col'
const NOTICE = 'max-w-sm text-center text-muted-foreground text-sm'

function AttachedTerminal(props: AgentTerminalSurfaceProps) {
  const { attachment, presentation, splitting, focused, terminalRef } = props
  const touch = isPhone()
  if (attachment.state !== ATTACHED || !attachment.sessionId) return null
  const active = props.isActivePane && props.isVisible
  const interactive = presentation === TERMINAL || (splitting && focused)
  return (
    <>
      <LazyXtermTerminal
        sessionId={attachment.sessionId}
        workspaceId={props.wsId}
        chatId={props.chatId}
        paneId={props.paneId}
        isActive={active && interactive}
        isVisible={props.isVisible && presentation !== CHAT}
        attachOnly
        flush
        ref={terminalRef}
      />
      {touch && interactive && (
        <TerminalKeyBar
          sessionId={attachment.sessionId}
          onSend={(bytes) => terminalRef?.current?.send(bytes)}
        />
      )}
    </>
  )
}

function IdleNotice({
  offline,
  onStartSession,
}: Pick<AgentTerminalSurfaceProps, 'offline' | 'onStartSession'>) {
  return (
    <div className={CENTERED}>
      {offline && <p className={NOTICE}>Offline — a session can start once the host is back.</p>}
      <Button
        pill
        type="button"
        variant="secondary"
        size="sm"
        data-testid="pane-resume"
        disabled={offline}
        onClick={onStartSession}
      >
        Start session
      </Button>
    </div>
  )
}

function AttachmentNotice(props: AgentTerminalSurfaceProps) {
  const { attachment } = props
  if (props.presentation === CHAT) return null
  if (attachment.state === ATTACHED && !attachment.sessionId) {
    return (
      <div className={CENTERED}>
        <p className={NOTICE}>This agent has no terminal view attached right now.</p>
      </div>
    )
  }
  if (attachment.state === 'reviving') {
    return (
      <div className={CENTERED}>
        <FlickerSpinner className="size-6 text-foreground" />
        <p className="text-muted-foreground text-center text-sm">{attachment.message}</p>
      </div>
    )
  }
  if (attachment.state === 'idle') return <IdleNotice {...props} />
  return null
}

function SurfaceControls({
  props,
  compact,
}: {
  props: AgentTerminalSurfaceProps
  compact: boolean
}) {
  const { presentation, providers, activeProviderId } = props
  const provider = providers.find((candidate) => candidate.id === activeProviderId)
  const showViewSwitch = presentation === TERMINAL && provider?.hasTerminal !== false
  return (
    <>
      <ProviderSwitchDropdown
        providers={providers}
        currentProviderId={activeProviderId}
        onSwitch={props.onSwitchProvider}
        disabled={props.switchDisabled}
        compact={compact}
      />
      {showViewSwitch && (
        <ViewSwitch
          presentation={presentation}
          splitEnabled={props.splitEnabled && provider?.hotswap === true}
          handoverBlocked={!provider?.hotswap && props.working}
          onSelect={props.onSelectPresentation}
        />
      )}
    </>
  )
}

function HeaderControls({
  props,
  headerSlot,
}: {
  props: AgentTerminalSurfaceProps
  headerSlot: HTMLElement | null
}) {
  const drawnBelow = isPhone()
  if (props.presentation === CHAT || drawnBelow) return null
  const controls = <SurfaceControls props={props} compact={Boolean(headerSlot)} />
  if (headerSlot) return createPortal(controls, headerSlot)
  return (
    <div
      className="flex items-center justify-end gap-3 py-2"
      style={{ paddingRight: props.gridSlack }}
    >
      {controls}
    </div>
  )
}

function ChatBarSlot({ presentation, footRef, footZoom }: AgentTerminalSurfaceProps) {
  if (!isPhone() || presentation !== TERMINAL) return null
  return <div ref={footRef} className="mt-auto shrink-0" style={{ zoom: footZoom }} />
}

function surfaceClassName({ splitting, presentation }: AgentTerminalSurfaceProps): string {
  if (splitting) return cn(SURFACE, 'relative min-h-0 min-w-0 shrink grow-0')
  return cn(SURFACE, 'h-full', presentation === TERMINAL ? '' : 'hidden')
}

function surfaceStyle({ headerClearancePx, splitting, basis }: AgentTerminalSurfaceProps) {
  const flexBasis = splitting ? { flexBasis: `${basis}%` } : undefined
  return { paddingTop: `${headerClearancePx}px`, ...flexBasis } as CSSProperties
}

export function AgentTerminalSurface(props: AgentTerminalSurfaceProps) {
  const { ref, splitting, focused, onTakeFocus, onDeadSpaceMouseDown } = props
  const headerSlot = useChatHeaderSlotElement()
  return (
    <div
      ref={ref}
      role="presentation"
      data-testid="agent-terminal-surface"
      data-surface-focused={splitting ? String(focused) : undefined}
      onFocusCapture={splitting ? onTakeFocus : undefined}
      onMouseDown={splitting ? onDeadSpaceMouseDown : undefined}
      className={surfaceClassName(props)}
      style={surfaceStyle(props)}
    >
      <AttachedTerminal {...props} />
      <AttachmentNotice {...props} />
      <HeaderControls props={props} headerSlot={headerSlot} />
      <ChatBarSlot {...props} />
    </div>
  )
}
