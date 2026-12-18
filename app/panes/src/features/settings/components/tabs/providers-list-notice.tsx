import { Button } from '@/components/ui/button/button'
import type { AgentProvidersStatus } from '@/features/settings/stores/types/agent-providers-status'
import { cn } from '@/lib/styling/class-names'
import { IS_MOBILE } from '@/lib/bridge/platform'

const NOTE_INSET = IS_MOBILE ? 'px-4' : 'px-1'

interface ProvidersListNoticeProps {
  status: AgentProvidersStatus
  onRetry?: () => void
}

function LoadingNotice() {
  return (
    <p
      data-testid="providers-loading"
      className={cn('ui-font ui-text-sm py-2 text-muted-foreground', NOTE_INSET)}
    >
      Loading agents…
    </p>
  )
}

function UnavailableNotice({ onRetry }: Pick<ProvidersListNoticeProps, 'onRetry'>) {
  return (
    <div
      data-testid="providers-unavailable"
      className={cn(
        'ui-font ui-text-sm flex items-center gap-2 py-2 text-muted-foreground',
        NOTE_INSET,
      )}
    >
      Crowbar could not load the agent list — it could not reach the daemon.
      {onRetry && (
        <Button size="xs" variant="outline" onClick={onRetry}>
          Retry
        </Button>
      )}
    </div>
  )
}

export function ProvidersListNotice({ status, onRetry }: ProvidersListNoticeProps) {
  if (status === 'loading') return <LoadingNotice />
  if (status === 'failed') return <UnavailableNotice onRetry={onRetry} />
  return (
    <p className={cn('ui-font ui-text-sm py-2 text-muted-foreground', NOTE_INSET)}>
      No agents available.
    </p>
  )
}
