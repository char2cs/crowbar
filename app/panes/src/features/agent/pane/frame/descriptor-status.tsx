import { useEffect, useState } from 'react'
import { getDescriptorReports } from '@/features/agent/api/provider/agent-providers-api'
import type { DescriptorReport } from '@/features/agent/api/provider/descriptor-report'
import { DescriptorChecks } from '@/features/agent/pane/frame/descriptor-checks'
import type { RemovalTarget } from '@/features/settings/types/removal-target'

const LOADING = 'loading'
const FAILED = 'failed'
const READY = 'ready'

const NONE: DescriptorReport[] = []

type Load =
  | { state: typeof LOADING }
  | { state: typeof FAILED }
  | { state: typeof READY; reports: DescriptorReport[] }

function useDescriptorLoad(): Load {
  const [load, setLoad] = useState<Load>({ state: LOADING })
  useEffect(() => {
    const controller = new AbortController()
    const settle = (next: Load) => controller.signal.aborted || setLoad(next)
    void getDescriptorReports().then(
      (reports) => settle({ state: READY, reports }),
      () => settle({ state: FAILED }),
    )
    return () => controller.abort()
  }, [])
  return load
}

function LoadNotice({ state }: { state: Load['state'] }) {
  if (state === LOADING) {
    return <p className="ui-font ui-text-sm text-muted-foreground">Checking descriptors…</p>
  }
  if (state === FAILED) {
    return (
      <p className="ui-font ui-text-sm text-muted-foreground">
        Crowbar could not check the descriptors — it could not reach the daemon.
      </p>
    )
  }
  return null
}

export function DescriptorStatus({ onRemove }: { onRemove: (target: RemovalTarget) => void }) {
  const load = useDescriptorLoad()
  return (
    <DescriptorChecks
      reports={load.state === READY ? load.reports : NONE}
      onRemove={onRemove}
      notice={<LoadNotice state={load.state} />}
    />
  )
}
