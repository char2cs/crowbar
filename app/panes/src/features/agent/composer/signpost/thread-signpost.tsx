import { useSlotFeed } from '@/features/agent/composer/slot/slot-feed'
import { ComposerSignpost } from '@/features/agent/composer/signpost/composer-signpost'
import { useUIState } from '@/features/window/stores/ui-state-store'
import { Button } from '@/components/ui/button/button'
import { useCoarsePointer } from '@/lib/interaction/coarse-pointer'
import type { Problem } from '@/lib/errors/problem/problem'

const FAILED = 'failed'
interface Failed {
  state: typeof FAILED
  error?: Problem
  retry: () => void
  remove: () => void
}

type Lifecycle = { state: 'pending' } | Failed

const UNEXPLAINED_FAILURE = 'This thread could not be created.'
const NEEDS_APPROVAL = 'needs_approval'

function approvalNeededBy(error: Problem | undefined): string | undefined {
  return error?.code === NEEDS_APPROVAL ? error.extension : undefined
}

function useOpenSettingsOf(): (extension: string) => void {
  const runCommand = useSlotFeed((state) => state.runCommand)
  return (extension) => {
    if (runCommand) return runCommand(`settings.extensions.${extension}`)
    useUIState.getState().openSettingsDialog('extensions')
  }
}

function FailedThread({ error, retry, remove }: Failed) {
  const openSettingsOf = useOpenSettingsOf()
  const touch = useCoarsePointer()
  const extension = approvalNeededBy(error)
  return (
    <div className="pill halted" role="status" data-touch={touch || undefined}>
      <span className="msg">{error?.message ?? UNEXPLAINED_FAILURE}</span>
      {extension && (
        <Button pill size="xs" onClick={() => openSettingsOf(extension)}>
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

export function ThreadSignpost({ lifecycle }: { lifecycle: Lifecycle }) {
  if (lifecycle.state === FAILED) return <FailedThread {...lifecycle} />
  return <ComposerSignpost reason="reviving" message="Preparing…" onOpenTerminal={() => {}} />
}
