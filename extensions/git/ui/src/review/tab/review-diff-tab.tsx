import { FileDashed } from '@phosphor-icons/react'
import { lazy, Suspense, useState, type Ref } from 'react'
import { createPortal } from 'react-dom'
import { useReviewFilesSummary } from '@/review/file/summary/use-review-files-summary'
import { useReviewOutline } from '@/review/file/summary/use-review-outline'
import type { SearchHit } from '@/review/search/model/search-hit'
import { CenteredState } from '@/review/pane/centered-state'
import { LoadingSpinner } from '@/review/control/basic/loading-spinner'
import type { DiffLayout } from './diff-layout'
import { DiffTabControls } from './diff-tab-controls'
import type { ReviewCodeViewHandle } from '@/review/code/review-code-view-handle'
import type { ScrollMemory } from '@/review/scroll/scroll-memory'
import type { FileReveal } from '@/review/scroll/file-reveal'
import { onFindShortcut } from './find-shortcut'
import type { LineRequest } from '@/review/scroll/line-request'
import { useRevealRequests } from '@/review/scroll/use-reveal-requests'

const ReviewCodeViewLazy = lazy(() =>
  import('@/review/code/review-code-view').then((module) => ({ default: module.ReviewCodeView })),
)

const ReviewSearchBarLazy = lazy(() =>
  import('@/review/search/bar/review-search-bar').then((module) => ({ default: module.ReviewSearchBar })),
)

interface ReviewDiffTabProps {
  onRetry(): void
  wsId: string
  diffStyle: DiffLayout
  onDiffStyleChange(next: DiffLayout): void
  scrollMemory: ScrollMemory
  toolbarHost: HTMLElement | null
  lineRequest?: LineRequest
  reveal?: FileReveal
  isActivePane?: boolean
  commit?: string
}

function EmptyDiff({ onRetry }: { onRetry(): void }) {
  return (
    <CenteredState>
      <FileDashed className="rv-icon-lg" />
      <span className="rv-text-sm">No changes between this branch and its parent.</span>
      <button type="button" onClick={onRetry} className="rv-link-button">
        Refresh
      </button>
    </CenteredState>
  )
}

function LoadingDiff({ commit }: { commit: string | undefined }) {
  const label = commit ? 'Loading commit diff' : 'Loading branch diff'
  return (
    <CenteredState>
      <LoadingSpinner label={label} />
    </CenteredState>
  )
}

function DiffSearch(
  props: ReviewDiffTabProps & { onClose(): void; onSelectHit(hit: SearchHit): void },
) {
  return (
    <Suspense fallback={null}>
      <ReviewSearchBarLazy
        wsId={props.wsId}
        commit={props.commit}
        onSelectHit={props.onSelectHit}
        onClose={props.onClose}
      />
    </Suspense>
  )
}

function DiffBody(props: ReviewDiffTabProps & { attachSurface: Ref<ReviewCodeViewHandle> }) {
  const { files } = useReviewFilesSummary(props.wsId, props.commit)
  const { outline } = useReviewOutline(props.wsId, props.commit)
  return (
    <div className="rv-diff-body">
      <Suspense fallback={<LoadingSpinner />}>
        <ReviewCodeViewLazy
          wsId={props.wsId}
          commit={props.commit}
          files={files}
          outline={outline}
          isActivePane={props.isActivePane}
          surfaceRef={props.attachSurface}
          diffStyle={props.diffStyle}
          scrollMemory={props.scrollMemory}
        />
      </Suspense>
    </div>
  )
}

function LoadedDiffTab(props: ReviewDiffTabProps) {
  const { diffStyle, toolbarHost, lineRequest, reveal, commit } = props
  const [searchOpen, setSearchOpen] = useState(false)
  const { attachSurface, surfaceRef } = useRevealRequests(reveal, lineRequest, commit)
  const selectHit = (hit: SearchHit) =>
    surfaceRef.current?.revealLine(hit.path, hit.lineNumber, hit.side)
  const controls = (
    <DiffTabControls
      diffStyle={diffStyle}
      searchOpen={searchOpen}
      onDiffStyleChange={props.onDiffStyleChange}
      onToggleSearch={() => setSearchOpen((open) => !open)}
    />
  )

  return (
    <div
      className="rv-diff-tab"
      onKeyDown={(event) => onFindShortcut(event, () => setSearchOpen(true))}
    >
      {toolbarHost && createPortal(controls, toolbarHost)}
      {searchOpen && (
        <DiffSearch {...props} onSelectHit={selectHit} onClose={() => setSearchOpen(false)} />
      )}
      <DiffBody {...props} attachSurface={attachSurface} />
    </div>
  )
}

export function ReviewDiffTab(props: ReviewDiffTabProps) {
  const { files, loaded } = useReviewFilesSummary(props.wsId, props.commit)
  if (!loaded) return <LoadingDiff commit={props.commit} />
  if (files.length === 0) return <EmptyDiff onRetry={props.onRetry} />
  return <LoadedDiffTab {...props} />
}
