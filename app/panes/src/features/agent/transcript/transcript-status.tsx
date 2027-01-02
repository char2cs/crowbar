import { Button } from '@/components/ui/button/button'
import { FlickerSpinner } from '@/components/ui/spinner/flicker-spinner'
import { TerminalIcon } from '@/features/agent/agent-icons'
import { retryFeed } from '@/features/agent/stores/feed/chat-feed'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'

interface TranscriptStatusProps {
  chatId: string
  status?: ChatFeed['status']
  empty: boolean
  refusal: string | undefined
  onOpenTerminal: () => void
}

export function TranscriptStatus(props: TranscriptStatusProps) {
  if (!props.empty) return null
  if (props.status === 'connecting') {
    return (
      <div className="flex flex-1 items-center justify-center gap-2 text-muted-foreground text-sm">
        <FlickerSpinner className="size-4" /> Loading messages…
      </div>
    )
  }
  if (props.status !== 'error') return null
  return (
    <div className="flex flex-1 flex-col items-center justify-center gap-3 text-center text-sm">
      <p>{props.refusal || 'Couldn’t reach this chat. Crowbar keeps trying.'}</p>
      <div className="flex items-center gap-2">
        <Button pill size="sm" variant="secondary" onClick={() => retryFeed(props.chatId)}>
          Try again
        </Button>
        <Button pill size="sm" variant="ghost" onClick={props.onOpenTerminal}>
          <TerminalIcon /> Terminal
        </Button>
      </div>
    </div>
  )
}
