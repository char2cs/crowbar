import type { ReviewThread } from '@/review/thread/review-thread'
import { DiffCodeView } from './diff-code-view'
import { HighlightWorkerPool } from './highlight-worker-pool'
import { ReviewBinaryFiles } from '@/review/image/review-binary-files'
import type { ReviewAnnotation } from '@/review/annotation/review-annotation'
import type { ReviewCodeViewProps } from './review-code-view-props'
import { useReviewSurface } from '@/review/surface/use-review-surface'

function ReviewCodeViewSurface(props: ReviewCodeViewProps) {
  const surface = useReviewSurface(props)
  const { binaries } = surface.model
  const { annotations, patchWindow } = surface
  return (
    <div className="rv-code-view">
      {binaries.length > 0 && (
        <ReviewBinaryFiles entries={binaries} scope={{ wsId: props.wsId, commit: props.commit }} />
      )}
      <DiffCodeView<ReviewThread>
        viewKey={surface.signature}
        ref={patchWindow.handleRef}
        containerRef={surface.markScroller}
        initialItems={surface.items}
        options={surface.options}
        onScroll={patchWindow.runWindow}
        onSelectedLinesChange={annotations.onSelectedLinesChange}
        className="rv-code-scroll"
        renderAnnotation={(annotation) =>
          annotations.renderAnnotation(annotation as ReviewAnnotation)
        }
        renderGutterUtility={annotations.renderGutterUtility}
        renderHeaderMetadata={surface.renderHeaderMetadata}
      />
    </div>
  )
}

export function ReviewCodeView(props: ReviewCodeViewProps) {
  return (
    <HighlightWorkerPool>
      <ReviewCodeViewSurface {...props} />
    </HighlightWorkerPool>
  )
}
