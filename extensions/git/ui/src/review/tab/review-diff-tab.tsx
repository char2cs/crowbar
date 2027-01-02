import { FileDashed, Warning } from '@phosphor-icons/react'
import { lazy, Suspense, useState, type ReactNode, type Ref } from 'react'
import { createPortal } from 'react-dom'
import type { FollowedListing } from '@/listing/feed/followed-listing'
import type { SearchHit } from '@/review/search/search-hit'
import { CenteredState } from '@/review/pane/centered-state'
import { LoadingSpinner } from '@/review/control/loading-spinner'
import { useShownLayout } from './use-shown-layout'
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
  import('@/review/search/bar/review-search-bar').then((module) => ({
    default: module.ReviewSearchBar,
  })),
)

interface ReviewDiffTabProps {
  listing: FollowedListing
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

interface NoDiffProps {
  icon: ReactNode
  said: string
  action: string
  onAction(): void
}

function NoDiff({ icon, said, action, onAction }: NoDiffProps) {
  return (
    <CenteredState>
      {icon}
      <span className="rv-text-sm">{said}</span>
      <button type="button" onClick={onAction} className="rv-link-button">
        {action}
      </button>
    </CenteredState>
  )
}

function FailedDiff({ onRetry }: { onRetry(): void }) {
  return (
    <NoDiff
      icon={<Warning className="rv-icon-lg" />}
      said="Could not load the changes on this branch."
      action="Try again"
      onAction={onRetry}
    />
  )
}

function EmptyDiff({ onRefresh }: { onRefresh(): void }) {
  return (
    <NoDiff
      icon={<FileDashed className="rv-icon-lg" />}
      said="No changes between this branch and its parent."
      action="Refresh"
      onAction={onRefresh}
    />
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

function IncompleteNote({ complete, refresh }: FollowedListing) {
  return (
    <div role="alert" className="rv-incomplete">
      {complete
        ? 'Could not update the list of changed files.'
        : 'Could not load all changed files.'}
      <button type="button" onClick={refresh} className="rv-link-button">
        Try again
      </button>
    </div>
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
  return (
    <div className="rv-diff-body">
      <Suspense fallback={<LoadingSpinner />}>
        <ReviewCodeViewLazy
          wsId={props.wsId}
          commit={props.commit}
          files={props.listing.files}
          complete={props.listing.complete}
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
  const { toolbarHost, lineRequest, reveal, commit } = props
  const { shown, choice } = useShownLayout(props.diffStyle)
  const [searchOpen, setSearchOpen] = useState(false)
  const { attachSurface, surfaceRef } = useRevealRequests(reveal, lineRequest, commit)
  const selectHit = (hit: SearchHit) =>
    surfaceRef.current?.revealLine(hit.path, hit.lineNumber, hit.side)
  const controls = (
    <DiffTabControls
      choice={choice}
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
      {props.listing.failed && <IncompleteNote {...props.listing} />}
      <DiffBody {...props} diffStyle={shown} attachSurface={attachSurface} />
    </div>
  )
}

export function ReviewDiffTab(props: ReviewDiffTabProps) {
  const { files, complete, failed, refresh } = props.listing
  if (files.length > 0) return <LoadedDiffTab {...props} />
  if (failed) return <FailedDiff onRetry={refresh} />
  if (!complete) return <LoadingDiff commit={props.commit} />
  return <EmptyDiff onRefresh={refresh} />
}
