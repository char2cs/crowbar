import { useEffect, useState } from 'react'
import { fetchRepoRisk } from '@/removerepo/work-at-risk-api'

export function useRepoLabel(folder: string): string | undefined {
  const [label, setLabel] = useState<string>()

  useEffect(() => {
    let current = true
    fetchRepoRisk(folder).then(
      (risk) => current && setLabel(risk.label),
      () => undefined,
    )
    return () => {
      current = false
    }
  }, [folder])

  return label
}
