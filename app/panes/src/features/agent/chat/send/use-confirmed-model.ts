import { useState } from 'react'

export function useConfirmedModel(key: string, liveModel: string | null) {
  const [confirmed, setConfirmed] = useState({ key, model: '' })
  const stale = confirmed.key !== key || confirmed.model !== liveModel
  if (liveModel && stale) setConfirmed({ key, model: liveModel })
  if (liveModel !== null) return liveModel
  return confirmed.key === key ? confirmed.model : ''
}
