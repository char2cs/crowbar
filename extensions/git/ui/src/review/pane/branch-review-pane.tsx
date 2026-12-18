import { useState } from 'react'
import { useReviewFilesSummary } from '@/review/file/summary/use-review-files-summary'
import { useReviewThreads } from '@/review/thread/feed/use-review-threads'
import { BranchReviewHeader } from './branch-review-header'
import { SegmentedTabs } from '@/review/control/overlay/segmented-tabs'
import type { DiffLayout } from '@/review/tab/diff-layout'
import { ScrollMemory } from '@/review/scroll/scroll-memory'
import type { FileReveal } from '@/review/scroll/file-reveal'
import { ReviewConversationView } from '@/review/thread/conversation/review-conversation-view'
import { ReviewDiffTab } from '@/review/tab/review-diff-tab'
import { reviewTabItems } from './review-tab-items'
import type { ReviewView } from './review-view'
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
  fileCount: number | undefined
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

export function BranchReviewPane(props: BranchReviewPaneProps) {
  const { wsId, view, onViewChange } = props
  const [toolbarHost, setToolbarHost] = useState<HTMLElement | null>(null)
  const [scrollMemory] = useState(() => new ScrollMemory())
  const [refresh, setRefresh] = useState(0)
  const { files, loaded } = useReviewFilesSummary(wsId)
  const { lineRequest, setView, jumpToLine } = useLineRequest(onViewChange)
  const stats = useBranchStats(files)

  return (
    <div className="rv-pane">
      <div className="rv-pane-top">
        <BranchReviewHeader stats={loaded ? stats : undefined} />
        <PaneTabs
          view={view}
          onChange={setView}
          wsId={wsId}
          fileCount={loaded ? files.length : undefined}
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
            key={refresh}
            onRetry={() => setRefresh((current) => current + 1)}
            scrollMemory={scrollMemory}
            toolbarHost={toolbarHost}
            lineRequest={lineRequest}
          />
        )}
      </div>
    </div>
  )
}
