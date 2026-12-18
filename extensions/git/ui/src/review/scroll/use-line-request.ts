import { useCallback, useState } from 'react'
import type { ReviewThread } from '@/review/thread/model/review-thread'
import type { LineRequest } from './line-request'
import type { ReviewView } from '@/review/pane/review-view'

function nextRequest(previous: LineRequest | undefined, thread: ReviewThread): LineRequest {
  return {
    path: thread.filePath,
    lineNumber: thread.lineNumber,
    side: thread.side,
    nonce: (previous?.nonce ?? 0) + 1,
  }
}

export function useLineRequest(onViewChange: (view: ReviewView) => void) {
  const [lineRequest, setLineRequest] = useState<LineRequest | undefined>()

  const setView = useCallback(
    (next: ReviewView) => {
      if (next === 'conversation') setLineRequest(undefined)
      onViewChange(next)
    },
    [onViewChange],
  )

  const jumpToLine = useCallback(
    (thread: ReviewThread) => {
      setLineRequest((previous) => nextRequest(previous, thread))
      setView('files')
    },
    [setView],
  )

  return { lineRequest, setView, jumpToLine }
}
