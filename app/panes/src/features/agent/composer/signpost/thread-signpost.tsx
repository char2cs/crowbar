import { useSlotFeed } from '@/features/agent/composer/slot/slot-feed'
import { ComposerSignpost } from '@/features/agent/composer/signpost/composer-signpost'
import { Button } from '@/components/ui/button/button'
import { IS_MOBILE } from '@/lib/shell/platform'
import type { Problem } from '@/lib/errors/problem/problem'

export type ThreadLifecycle =
  { state: 'pending' } | { state: 'failed'; error?: Problem; retry: () => void; remove: () => void }

const UNEXPLAINED_FAILURE = 'This thread could not be created.'
const NEEDS_APPROVAL = 'needs_approval'

function approvalNeededBy(error: Problem | undefined): string | undefined {
  return error?.code === NEEDS_APPROVAL ? error.extension : undefined
}

function FailedThread({ error, retry, remove }: Extract<ThreadLifecycle, { state: 'failed' }>) {
  const runCommand = useSlotFeed((state) => state.runCommand)
  const extension = approvalNeededBy(error)
  const message = extension
    ? `${extension} needs approval in Settings › Extensions`
    : (error?.message ?? UNEXPLAINED_FAILURE)
  return (
    <div className="pill halted" role="status" data-touch={IS_MOBILE || undefined}>
      <span className="msg">{message}</span>
      {extension && runCommand && (
        <Button pill size="xs" onClick={() => runCommand(`settings.extensions.${extension}`)}>
          Open settings
        </Button>
      )}
      <Button pill size="xs" variant="secondary" onClick={retry}>
        Retry
      </Button>
      <Button pill size="xs" variant="secondary" onClick={remove}>
        Delete
      </Button>
    </div>
  )
}

export function ThreadSignpost({ lifecycle }: { lifecycle: ThreadLifecycle }) {
  if (lifecycle.state === 'failed') return <FailedThread {...lifecycle} />
  return <ComposerSignpost reason="reviving" message="Preparing…" onOpenTerminal={() => {}} />
}
