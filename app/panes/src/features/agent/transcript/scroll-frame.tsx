import type { ReactNode } from 'react'
import { copyWithoutAnchors } from '@/features/agent/transcript/lib/payload/plain-copy'
import type { useTranscriptScroll } from '@/features/agent/transcript/hooks/pin/use-transcript-scroll'

interface ScrollFrameProps {
  anchor: ReturnType<typeof useTranscriptScroll>['anchor']
  floor: number
  released: boolean
  children: ReactNode
}

export function ScrollFrame({ anchor, floor, released, children }: ScrollFrameProps) {
  return (
    <div
      className="scroll"
      data-testid="agent-message-list"
      ref={anchor.scrollRef}
      onScroll={anchor.onScroll}
      onCopy={copyWithoutAnchors}
      {...anchor.intent}
    >
      <div className="scroll-spacer" aria-hidden="true" />
      <div
        className="center stream"
        style={floor > 0 ? { minHeight: floor } : undefined}
        data-pin={released ? 'released' : undefined}
      >
        {children}
        <div className="dock-spacer" aria-hidden="true" />
      </div>
    </div>
  )
}
