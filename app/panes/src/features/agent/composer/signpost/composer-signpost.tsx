import { FlickerSpinner } from '@/components/ui/spinner/flicker-spinner'
import { StopIcon, TerminalIcon } from '@/features/agent/shared/agent-icons'
<<<<<<< HEAD:app/panes/src/features/agent/composer/composer-signpost.tsx
import { Button } from '@/components/ui/button/button'
import { IS_MOBILE } from '@/lib/bridge/platform'
import type { AgentTerminalAnswer } from '@/features/agent/api/prompt/agent-terminal-answer'
import type { SignpostReason } from '@/features/agent/composer/signpost/signpost-reason'
=======
import { Button } from '@/components/ui/button/button'
import { IS_MOBILE } from '@/lib/bridge/platform'
import type { AgentTerminalAnswer } from '@/features/agent/api/prompt/agent-terminal-answer'
import type { SignpostReason } from '@/features/agent/composer/signpost/signpost-reason'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/signpost/composer-signpost.tsx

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
  return (
    <div className="pill halted" role="status" data-touch={IS_MOBILE || undefined}>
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
