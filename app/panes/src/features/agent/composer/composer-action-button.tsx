import { FlickerSpinner } from '@/components/ui/flicker-spinner'
import { WithTooltip } from '@/components/ui/with-tooltip'
import { QueueIcon, StopIcon, UpIcon } from '@/features/agent/shared/agent-icons'
import { cn } from '@/lib/class-names'

interface ComposerActionButtonProps {
  hasText: boolean
  working: boolean
  canStop: boolean
  sending: boolean
  idleLabel?: string
  sendBlockedReason?: string
  onSend: () => void
  onStop?: () => void
}

export function ComposerActionButton({
  hasText,
  working,
  canStop,
  sending,
  idleLabel = 'Send prompt',
  sendBlockedReason,
  onSend,
  onStop,
}: ComposerActionButtonProps) {
  const stopping = (working || sending) && canStop && !hasText
  const queueing = hasText && (working || (sending && canStop))
  const sendingVisual = !stopping && !hasText && sending
  const idle = !stopping && !sendingVisual && !hasText
  const blocked = sendBlockedReason !== undefined && hasText
  const inert = idle || sendingVisual || blocked

  const label = stopping
    ? 'Stop this turn'
    : queueing
      ? 'Queue this message'
      : sendingVisual
        ? 'Sending'
        : idleLabel
  const title = stopping
    ? 'Stop this turn — Esc'
    : blocked
      ? sendBlockedReason
      : queueing
        ? 'Queue — sends when this turn ends'
        : sendingVisual
          ? 'Sending…'
          : 'Send — Enter'

  return (
    <WithTooltip
      content={title}
      trigger={
        <button
          type="button"
          className={cn('send', stopping && 'halt', queueing && 'queue', inert && 'off')}
          disabled={inert}
          aria-label={label}
          onMouseDown={(e) => e.preventDefault()}
          onClick={stopping ? onStop : onSend}
        >
          {stopping ? (
            <StopIcon size={16} />
          ) : queueing ? (
            <QueueIcon size={16} />
          ) : sendingVisual ? (
            <FlickerSpinner className="size-4" />
          ) : (
            <UpIcon size={16} />
          )}
        </button>
      }
    />
  )
}
