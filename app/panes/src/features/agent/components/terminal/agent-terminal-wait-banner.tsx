import { TerminalIcon } from '@phosphor-icons/react'
<<<<<<< HEAD:app/panes/src/features/agent/components/agent-terminal-wait-banner.tsx
import { Button } from '@/components/ui/button/button'
import { TERMINAL_WAIT_TRUST } from '@/features/agent/api/chat/agent-chat-reads'
import type { AgentTerminalAnswer } from '@/features/agent/api/prompt/agent-terminal-answer'
=======
import { Button } from '@/components/ui/button/button'
import { TERMINAL_WAIT_TRUST } from '@/features/agent/api/chat/agent-chat-reads'
import type { AgentTerminalAnswer } from '@/features/agent/api/prompt/agent-terminal-answer'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/components/terminal/agent-terminal-wait-banner.tsx

interface AgentTerminalWaitBannerProps {
  kind: string
  providerLabel: string
  onOpenTerminal: () => void
  answers?: AgentTerminalAnswer[]
  onAnswer?: (answerId: string) => void
}

export function AgentTerminalWaitBanner({
  kind,
  providerLabel,
  onOpenTerminal,
  answers,
  onAnswer,
}: AgentTerminalWaitBannerProps) {
  const who = providerLabel || 'The agent'
  const what =
    kind === TERMINAL_WAIT_TRUST
      ? `${who} is asking whether you trust this folder.`
      : `${who} is waiting for input in its terminal.`

  return (
    <div
      className="flex h-[38px] items-center gap-3 rounded-full pointer-coarse:h-auto pointer-coarse:min-h-[38px] pointer-coarse:flex-wrap pointer-coarse:justify-end pointer-coarse:gap-y-2 pointer-coarse:rounded-[22px] pointer-coarse:py-2.5 border border-warning/40 bg-warning/10 px-3.5 text-sm"
      role="alert"
      data-testid="agent-terminal-wait"
      data-wait-kind={kind}
    >
      <p className="min-w-0 truncate text-warning-foreground dark:text-warning pointer-coarse:flex-[1_1_14rem] pointer-coarse:whitespace-normal pointer-coarse:overflow-visible">
        {what} <span className="text-muted-foreground">Crowbar can’t answer this one.</span>
      </p>
      <div className="ml-auto flex shrink-0 items-center gap-1.5">
        {answers?.map((answer) => (
          <Button pill key={answer.id} size="xs" onClick={() => onAnswer?.(answer.id)}>
            {answer.label}
          </Button>
        ))}
        <Button pill size="xs" variant="secondary" onClick={onOpenTerminal}>
          <TerminalIcon /> Open Terminal
        </Button>
      </div>
    </div>
  )
}
