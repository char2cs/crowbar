import { useCallback, useEffect, useState } from 'react'
import { getDescriptorReports } from '@/features/agent/api/provider/agent-providers-api'
import {
  isBlockedCustom,
  type DescriptorReport,
} from '@/features/agent/api/provider/descriptor-report'
import { reportBackground } from '@/lib/errors/report'

const NONE: DescriptorReport[] = []
const CHECK = { action: 'Could not check the descriptors' }

const readBlocked = (hostId: string) =>
  getDescriptorReports(hostId).then((reports) => ({
    hostId,
    blocked: reports.filter(isBlockedCustom),
  }))

export function useBlockedDescriptors(hostId: string) {
  const [read, setRead] = useState({ hostId, blocked: NONE })
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    const controller = new AbortController()
    void readBlocked(hostId).then(
      (next) => controller.signal.aborted || setRead(next),
      (error) => reportBackground(error, CHECK),
    )
    return () => controller.abort()
  }, [hostId, attempt])

  const recheck = useCallback(() => setAttempt((n) => n + 1), [])
  return { blocked: read.hostId === hostId ? read.blocked : NONE, recheck }
}
