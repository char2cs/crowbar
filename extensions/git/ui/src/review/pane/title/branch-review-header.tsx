import { ArrowRight } from '@phosphor-icons/react'
import type { BranchStats } from '@/review/pane/branch-stats'
import type { ReviewSubject } from './review-subject'

const UNTITLED = 'Branch review'

interface BranchReviewHeaderProps {
  subject: ReviewSubject
  stats?: BranchStats
}

function BranchNames({ branch, parent }: Pick<ReviewSubject, 'branch' | 'parent'>) {
  if (!branch) return null
  return (
    <div className="rv-branches">
      <span className="rv-branch" title={branch}>
        {branch}
      </span>
      {parent && (
        <>
          <ArrowRight aria-hidden />
          <span className="rv-branch rv-branch-parent" title={parent}>
            {parent}
          </span>
        </>
      )}
    </div>
  )
}

function Stats({ files, lines }: BranchStats) {
  return (
    <span className="rv-header-stats rv-mono">
      <span>
        {files} file{files === '1' ? '' : 's'}
      </span>
      {lines && <span className="rv-added">+{lines.additions}</span>}
      {lines && <span className="rv-deleted">-{lines.deletions}</span>}
    </span>
  )
}

export function BranchReviewHeader({ subject, stats }: BranchReviewHeaderProps) {
  const { title, branch, parent } = subject
  return (
    <div className="rv-header">
      <h1 className="rv-title">{title || branch || UNTITLED}</h1>
      <div className="rv-header-facts">
        <BranchNames branch={branch} parent={parent} />
        {stats && <Stats {...stats} />}
      </div>
    </div>
  )
}
