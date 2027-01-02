import type { CSSProperties } from 'react'
import type { ReviewAnnotation } from '@/review/annotation/review-annotation'
import { ReviewBinaryFiles } from '@/review/image/review-binary-files'
import { useReviewSurface } from '@/review/surface/use-review-surface'
import type { ReviewThread } from '@/review/thread/review-thread'
import { DiffCodeView } from './diff-code-view'
import { HighlightWorkerPool } from './highlight-worker-pool'
import type { ReviewCodeViewProps } from './review-code-view-props'

function markScroller(node: HTMLDivElement | null): void {
  if (node) node.dataset.reviewCodeViewScroller = ''
}

function ReviewCodeViewSurface(props: ReviewCodeViewProps) {
  const { wsId, commit } = props
  const surface = useReviewSurface(props)
  const { binaries, annotations, patchWindow, options, header, renderHeader } = surface
  const style = { '--rv-file-header': `${header.height}px` } as CSSProperties
  return (
    <div className="rv-code-view" data-header-rows={header.rows} style={style}>
      {binaries.length > 0 && <ReviewBinaryFiles files={binaries} scope={{ wsId, commit }} />}
      <DiffCodeView<ReviewThread>
        ref={patchWindow.handleRef}
        containerRef={markScroller}
        options={options}
        onScroll={patchWindow.scrolled}
        onSelectedLinesChange={annotations.onSelectedLinesChange}
        className="rv-code-scroll"
        renderAnnotation={(annotation) =>
          annotations.renderAnnotation(annotation as ReviewAnnotation)
        }
        renderGutterUtility={annotations.renderGutterUtility}
        renderCustomHeader={renderHeader}
      />
    </div>
  )
}

export function ReviewCodeView(props: ReviewCodeViewProps) {
  return (
    <HighlightWorkerPool>
      <ReviewCodeViewSurface key={`${props.wsId}\u0000${props.commit ?? ''}`} {...props} />
    </HighlightWorkerPool>
  )
}
