import { useCallback, useEffect, useRef, useState } from 'react'
import type { ReviewCodeViewHandle } from '@/review/code/review-code-view-handle'
import type { FileReveal } from './file-reveal'
import type { LineRequest } from './line-request'

export function useRevealRequests(
  reveal: FileReveal | undefined,
  lineRequest: LineRequest | undefined,
  commit: string | undefined,
) {
  const [surface, setSurface] = useState<ReviewCodeViewHandle | null>(null)
  const surfaceRef = useRef<ReviewCodeViewHandle | null>(null)
  const attachSurface = useCallback((handle: ReviewCodeViewHandle | null) => {
    surfaceRef.current = handle
    setSurface(handle)
  }, [])
  const consumedReveal = useRef(0)
  const consumedLine = useRef(0)

  useEffect(() => {
    if (commit) return
    if (!surface || !reveal) return
    if (consumedReveal.current === reveal.nonce) return
    consumedReveal.current = reveal.nonce
    surface.revealFile(reveal.path)
  }, [surface, reveal, commit])

  useEffect(() => {
    if (!surface || !lineRequest) return
    if (consumedLine.current === lineRequest.nonce) return
    consumedLine.current = lineRequest.nonce
    surface.revealLine(lineRequest.path, lineRequest.lineNumber, lineRequest.side)
  }, [surface, lineRequest])

  return { attachSurface, surfaceRef }
}
