import { useRef, useState } from 'react'
import { useTranscriptAnchor } from '@/features/agent/hooks/transcript/use-transcript-anchor'
import type { TranscriptScrollPosition } from '@/features/agent/hooks/transcript/transcript-scroll-position'
import {
  observeScrollOffsetFor,
  observeScrollRectFor,
} from '@/features/agent/transcript/lib/layout/scroll-observers'

interface ScrollQuery {
  loadingHistory: boolean
  initialPosition?: TranscriptScrollPosition | null
  onPositionChange?: (position: TranscriptScrollPosition) => void
  visible?: boolean
  arriving: boolean
}

type OffsetReport = (offset: number) => void

export function useTranscriptScroll(query: ScrollQuery) {
  const reportOffset = useRef<OffsetReport | null>(null)
  const anchor = useTranscriptAnchor({ ...query, onWrite: (top) => reportOffset.current?.(top) })
  const [observeElementRect] = useState(() => observeScrollRectFor(anchor.notifyReflow))
  const [observeOffset] = useState(() =>
    observeScrollOffsetFor((report) => {
      reportOffset.current = report
    }),
  )
  return { anchor, observeElementRect, observeOffset }
}
