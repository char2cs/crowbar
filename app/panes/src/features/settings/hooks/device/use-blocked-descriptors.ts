import { useCallback, useEffect, useState } from 'react'
import { getDescriptorReports } from '@/features/agent/api/provider/agent-providers-api'
import {
  isBlockedCustom,
  type DescriptorReport,
} from '@/features/agent/api/provider/descriptor-report'
import { reportBackground } from '@/lib/errors/report'

const NONE: DescriptorReport[] = []

export function useBlockedDescriptors(hostId: string) {
  const [read, setRead] = useState({ hostId, blocked: NONE })
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    let current = true
    void getDescriptorReports(hostId).then(
      (reports) => current && setRead({ hostId, blocked: reports.filter(isBlockedCustom) }),
      (error) => reportBackground(error, { action: 'Could not check the descriptors' }),
    )
    return () => {
      current = false
    }
  }, [hostId, attempt])

  const recheck = useCallback(() => setAttempt((n) => n + 1), [])
  return { blocked: read.hostId === hostId ? read.blocked : NONE, recheck }
}
