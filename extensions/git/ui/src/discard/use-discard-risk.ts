import { useEffect, useState } from 'react'
import type { DiscardLoad } from '@/discard/discard-load'
import { fetchDiscardRisk } from '@/discard/work-at-risk-api'

export function useDiscardRisk(folder: string, dropBranch: boolean): DiscardLoad {
  const [load, setLoad] = useState<DiscardLoad>({ status: 'loading' })

  useEffect(() => {
    let current = true
    fetchDiscardRisk(folder, dropBranch).then(
      (risk) => current && setLoad({ status: 'ready', risk }),
      () => current && setLoad({ status: 'failed' }),
    )
    return () => {
      current = false
    }
  }, [folder, dropBranch])

  return load
}
