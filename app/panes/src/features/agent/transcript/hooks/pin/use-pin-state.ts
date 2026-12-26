import { useState } from 'react'
import { useChatStore } from '@/features/agent/stores/chat-store'

interface PinQuery {
  chatId: string
  working: boolean
}

interface ReleaseQuery {
  pinnedId: string | null
  turnOver: boolean
  holding: boolean
}

export function usePinState({ chatId, working }: PinQuery) {
  const [pinnedId, setPinnedId] = useState<string | null>(null)
  const pinnedState = useChatStore((s) =>
    pinnedId ? s.feeds[chatId]?.facts.prompts[pinnedId.slice(2)]?.state : undefined,
  )
  const turnOver = !working && pinnedState !== undefined && pinnedState !== 'pending'
  return { pinnedId, setPinnedId, turnOver }
}

export function usePinRelease({ pinnedId, turnOver, holding }: ReleaseQuery): boolean {
  const [releasedId, setReleasedId] = useState<string | null>(null)
  const releaseFor = turnOver ? (holding ? pinnedId : releasedId) : null
  if (releaseFor !== releasedId) setReleasedId(releaseFor)
  return turnOver && releaseFor === pinnedId
}
