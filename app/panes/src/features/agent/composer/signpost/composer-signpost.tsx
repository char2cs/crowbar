import { FlickerSpinner } from '@/components/ui/spinner/flicker-spinner'
import { StopIcon, TerminalIcon } from '@/features/agent/agent-icons'
import { Button } from '@/components/ui/button/button'
import { useCoarsePointer } from '@/lib/interaction/coarse-pointer'
import type { AgentTerminalAnswer } from '@/core/entities/wire/chat/agent-terminal-answer'
import type { SignpostReason } from '@/features/agent/composer/signpost/signpost-reason'

const STOP_ICON_PX = 12

interface ComposerSignpostProps {
  reason: SignpostReason
  message: string
  onOpenTerminal: () => void
  answers?: AgentTerminalAnswer[]
  onAnswer?: (answerId: string) => void
  onStop?: () => void
}

export function ComposerSignpost({
  reason,
  message,
  onOpenTerminal,
  answers,
  onAnswer,
  onStop,
}: ComposerSignpostProps) {
  const touch = useCoarsePointer()
  return (
    <div className="pill halted" role="status" data-touch={touch || undefined}>
      {reason === 'reviving' && <FlickerSpinner className="size-4" />}
      <span className="msg">{message}</span>
      {reason === 'terminal_wait' &&
        answers?.map((answer) => (
          <Button pill key={answer.id} size="xs" onClick={() => onAnswer?.(answer.id)}>
            {answer.label}
          </Button>
        ))}
      {(reason === 'unsupported' || reason === 'terminal_wait') && (
        <Button pill size="xs" variant="secondary" onClick={onOpenTerminal}>
          <TerminalIcon /> Terminal
        </Button>
      )}
      {onStop && (
        <Button pill size="xs" variant="secondary" aria-label="Stop this turn" onClick={onStop}>
          <StopIcon size={STOP_ICON_PX} /> Stop
        </Button>
      )}
    </div>
  )
}
