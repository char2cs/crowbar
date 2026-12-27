import { useState } from 'react'
import { useListing } from '@/listing/feed/use-listing'
import { useReviewThreads } from '@/review/thread/use-review-threads'
import { BranchReviewHeader } from './title/branch-review-header'
import { useReviewSubject } from './title/use-review-subject'
import { SegmentedTabs } from '@/review/overlay/segmented-tabs'
import type { DiffLayout } from '@/review/tab/diff-layout'
import { ScrollMemory } from '@/review/scroll/scroll-memory'
import type { FileReveal } from '@/review/scroll/file-reveal'
import { ReviewConversationView } from '@/review/thread/conversation/review-conversation-view'
import { ReviewDiffTab } from '@/review/tab/review-diff-tab'
import { reviewTabItems } from './review-tab-items'
import type { ReviewView } from './review-view'
import type { BranchStats } from './branch-stats'
import { useBranchStats } from './use-branch-stats'
import { useLineRequest } from '@/review/scroll/use-line-request'

interface BranchReviewPaneProps {
  wsId: string
  view: ReviewView
  onViewChange(view: ReviewView): void
  diffStyle: DiffLayout
  onDiffStyleChange(next: DiffLayout): void
  reveal?: FileReveal
  isActivePane?: boolean
}

interface PaneTabsProps {
  view: ReviewView
  onChange(view: ReviewView): void
  wsId: string
  fileCount: string | undefined
  setToolbarHost(host: HTMLElement | null): void
}

function PaneTabs({ view, onChange, wsId, fileCount, setToolbarHost }: PaneTabsProps) {
  const threadCount = useReviewThreads(wsId).length
  return (
    <div className="rv-pane-tabs">
      <SegmentedTabs
        label="Review view"
        value={view}
        onChange={onChange}
        items={reviewTabItems(threadCount, fileCount)}
      />
      <div ref={setToolbarHost} className="rv-toolbar-host" />
    </div>
  )
}

function PaneTitle({ wsId, stats }: { wsId: string; stats: BranchStats | undefined }) {
  return <BranchReviewHeader subject={useReviewSubject(wsId)} stats={stats} />
}

export function BranchReviewPane(props: BranchReviewPaneProps) {
  const { wsId, view, onViewChange } = props
  const [toolbarHost, setToolbarHost] = useState<HTMLElement | null>(null)
  const [scrollMemory] = useState(() => new ScrollMemory())
  const listing = useListing({ wsId })
  const stats = useBranchStats(listing)
  const { lineRequest, setView, jumpToLine } = useLineRequest(onViewChange)

  return (
    <div className="rv-pane">
      <div className="rv-pane-top">
        <PaneTitle wsId={wsId} stats={stats} />
        <PaneTabs
          view={view}
          onChange={setView}
          wsId={wsId}
          fileCount={stats?.files}
          setToolbarHost={setToolbarHost}
        />
      </div>
      <div className="rv-pane-body">
        {view === 'conversation' ? (
          <div className="rv-scroll">
            <ReviewConversationView wsId={wsId} onJumpToLine={jumpToLine} />
          </div>
        ) : (
          <ReviewDiffTab
            {...props}
            listing={listing}
            scrollMemory={scrollMemory}
            toolbarHost={toolbarHost}
            lineRequest={lineRequest}
          />
        )}
      </div>
    </div>
  )
}
