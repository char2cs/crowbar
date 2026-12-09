import { request } from '@crowbar/pane-sdk'
import { useEffect, useState } from 'react'
import type { DiscardLoad } from '@/discard/discard-load'
import type { DiscardQuery } from '@/discard/discard-query'
import type { DiscardRisk } from '@/discard/discard-risk'

const WORK_AT_RISK_ACTION = 'git.work-at-risk'

export function useDiscardRisk(query: DiscardQuery): DiscardLoad {
  const [load, setLoad] = useState<DiscardLoad>({ status: 'loading' })
  const { folder, dropBranch } = query

  useEffect(() => watchRisk({ folder, dropBranch }, setLoad), [folder, dropBranch])

  return load
}

function watchRisk(query: DiscardQuery, onLoad: (load: DiscardLoad) => void): () => void {
  let current = true
  const publish = (load: DiscardLoad) => {
    if (current) onLoad(load)
  }
  request(WORK_AT_RISK_ACTION, query).then(
    (risk) => publish({ status: 'ready', risk: risk as DiscardRisk }),
    () => publish({ status: 'failed' }),
  )
  return () => {
    current = false
  }
}
