import type { GitDiff } from '@/review/file/git-diff'
import { useState } from 'react'
import { useReviewFilesSummary } from '@/review/file/summary/use-review-files-summary'
import { useReviewThreads } from '@/review/thread/feed/use-review-threads'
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

interface PaneTitleProps {
  wsId: string
  files: readonly GitDiff[]
  loaded: boolean
}

function PaneTitle({ wsId, files, loaded }: PaneTitleProps) {
  const subject = useReviewSubject(wsId)
  const stats = useBranchStats(files)
  return <BranchReviewHeader subject={subject} stats={loaded ? stats : undefined} />
}

export function BranchReviewPane(props: BranchReviewPaneProps) {
  const { wsId, view, onViewChange } = props
  const [toolbarHost, setToolbarHost] = useState<HTMLElement | null>(null)
  const [scrollMemory] = useState(() => new ScrollMemory())
  const [refresh, setRefresh] = useState(0)
  const { files, loaded } = useReviewFilesSummary(wsId)
  const { lineRequest, setView, jumpToLine } = useLineRequest(onViewChange)

  return (
    <div className="rv-pane">
      <div className="rv-pane-top">
        <PaneTitle wsId={wsId} files={files} loaded={loaded} />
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
