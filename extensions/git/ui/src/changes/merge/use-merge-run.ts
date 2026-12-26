import { useState } from 'react'
import type { MergeRun } from './merge-run'
import type { MergeWork } from './merge-work'

function failureText(error: unknown): string {
  return error instanceof Error ? error.message : String(error)
}

export function useMergeRun(refresh: () => void): MergeRun {
  const [running, setRunning] = useState<MergeWork | null>(null)
  const [failure, setFailure] = useState<string | null>(null)
  const fail = (error: unknown) => setFailure(failureText(error))

  const run = async (work: MergeWork, job: Promise<void>): Promise<void> => {
    setRunning(work)
    setFailure(null)
    await job.catch(fail)
    setRunning(null)
    refresh()
  }

  return {
    running,
    failure,
    fail,
    run,
  }
}
