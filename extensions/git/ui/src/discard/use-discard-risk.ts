import { request } from '@crowbar/pane-sdk'
import { useEffect, useState } from 'react'
import type { DiscardLoad } from '@/discard/risk/discard-load'
import type { DiscardQuery } from '@/discard/risk/discard-query'
import { isDiscardRisk } from '@/discard/risk/discard-risk'
import { WORK_AT_RISK_ACTION } from '@/discard/risk/work-at-risk'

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
    (risk) => publish(isDiscardRisk(risk) ? { status: 'ready', risk } : { status: 'failed' }),
    () => publish({ status: 'failed' }),
  )
  return () => {
    current = false
  }
}
