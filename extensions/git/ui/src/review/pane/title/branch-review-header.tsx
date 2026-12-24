import { ArrowRight } from '@phosphor-icons/react'
import type { ReviewSubject } from './review-subject'

const UNTITLED = 'Branch review'

interface BranchReviewHeaderProps {
  subject: ReviewSubject
  stats?: { files: number; additions: number; deletions: number }
}

function BranchNames({ branch, parent }: Pick<ReviewSubject, 'branch' | 'parent'>) {
  if (!branch) return null
  return (
    <div className="rv-branches">
      <span className="rv-branch" title={branch}>
        {branch}
      </span>
      {Boolean(parent) && (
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

export function BranchReviewHeader({ subject, stats }: BranchReviewHeaderProps) {
  const { title, branch, parent } = subject
  return (
    <div className="rv-header">
      <h1 className="rv-title">{title || branch || UNTITLED}</h1>
      <div className="rv-header-facts">
        <BranchNames branch={branch} parent={parent} />
        {stats && (
          <span className="rv-header-stats rv-mono">
            <span>
              {stats.files} file{stats.files === 1 ? '' : 's'}
            </span>
            <span className="rv-added">+{stats.additions}</span>
            <span className="rv-deleted">-{stats.deletions}</span>
          </span>
        )}
      </div>
    </div>
  )
}
