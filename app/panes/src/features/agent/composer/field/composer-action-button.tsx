import { FlickerSpinner } from '@/components/ui/spinner/flicker-spinner'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { QueueIcon, StopIcon, UpIcon } from '@/features/agent/agent-icons'
import { cn } from '@/lib/styling/class-names'
import { keepFocus } from '@/lib/interaction/keep-focus'

const ICON_SIZE = 16
const MODE = {
  stop: 'stop',
  queue: 'queue',
  send: 'send',
  sending: 'sending',
  idle: 'idle',
} as const

type Mode = (typeof MODE)[keyof typeof MODE]

const TITLES: Partial<Record<Mode, string>> = {
  stop: 'Stop this turn — Esc',
  queue: 'Queue — sends when this turn ends',
  sending: 'Sending…',
}

interface ComposerActionButtonProps {
  hasText: boolean
  working: boolean
  takesMidTurn?: boolean
  canStop: boolean
  sending: boolean
  idleLabel?: string
  sendKeys?: string
  sendBlockedReason?: string
  onSend: () => void
  onStop?: () => void
}

function modeOf({
  hasText,
  working,
  canStop,
  sending,
  takesMidTurn,
}: Pick<
  ComposerActionButtonProps,
  'hasText' | 'working' | 'canStop' | 'sending' | 'takesMidTurn'
>): Mode {
  const running = working || sending
  const stopping = running && canStop && !hasText
  if (stopping) return MODE.stop
  const busy = working || (sending && canStop)
  const queueing = hasText && busy && !takesMidTurn
  if (queueing) return MODE.queue
  if (hasText) return MODE.send
  return sending ? MODE.sending : MODE.idle
}

function labelOf(mode: Mode, idleLabel: string): string {
  if (mode === MODE.stop) return 'Stop this turn'
  if (mode === MODE.queue) return 'Queue this message'
  return mode === MODE.sending ? 'Sending' : idleLabel
}

function ActionIcon({ mode }: { mode: Mode }) {
  if (mode === MODE.stop) return <StopIcon size={ICON_SIZE} />
  if (mode === MODE.queue) return <QueueIcon size={ICON_SIZE} />
  if (mode === MODE.sending) return <FlickerSpinner className="size-4" />
  return <UpIcon size={ICON_SIZE} />
}

export function ComposerActionButton({
  hasText,
  working,
  takesMidTurn,
  canStop,
  sending,
  idleLabel = 'Send prompt',
  sendKeys = 'Enter',
  sendBlockedReason,
  onSend,
  onStop,
}: ComposerActionButtonProps) {
  const mode = modeOf({ hasText, working, canStop, sending, takesMidTurn })
  const blocked = sendBlockedReason !== undefined && hasText
  const inert = mode === MODE.idle || mode === MODE.sending || blocked
  const className = cn(
    'send',
    mode === MODE.stop && 'halt',
    mode === MODE.queue && 'queue',
    inert && 'off',
  )

  return (
    <WithTooltip
      content={blocked ? sendBlockedReason : (TITLES[mode] ?? `Send — ${sendKeys}`)}
      trigger={
        <button
          type="button"
          className={className}
          disabled={inert}
          aria-label={labelOf(mode, idleLabel)}
          onMouseDown={keepFocus}
          onClick={mode === MODE.stop ? onStop : onSend}
        >
          <ActionIcon mode={mode} />
        </button>
      }
    />
  )
}
