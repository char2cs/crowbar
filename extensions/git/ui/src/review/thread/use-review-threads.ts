import { useEffect, useState } from 'react'
import { followThreads } from '@/frame/follow-review'
import { listThreads } from '@/review/gitcall/review-api'
import { deliverRead } from '@/review/read/deliver-read'
import type { ReviewThread } from './review-thread'

const NO_THREADS: ReviewThread[] = []

function followReviewThreads(wsId: string, show: (threads: ReviewThread[]) => void): () => void {
  const watch = { cancelled: false }
  const sink = { arrived: show, failed: () => undefined }
  const load = () => void deliverRead(listThreads(wsId), sink, watch)
  load()
  const stop = followThreads(load)
  return () => {
    watch.cancelled = true
    stop()
  }
}

export function useReviewThreads(wsId: string): ReviewThread[] {
  const [held, setHeld] = useState({ wsId, threads: NO_THREADS })
  useEffect(() => followReviewThreads(wsId, (threads) => setHeld({ wsId, threads })), [wsId])
  return held.wsId === wsId ? held.threads : NO_THREADS
}
