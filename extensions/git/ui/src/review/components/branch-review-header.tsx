interface BranchReviewHeaderProps {
  stats?: { files: number; additions: number; deletions: number }
}

export function BranchReviewHeader({ stats }: BranchReviewHeaderProps) {
  return (
    <div className="rv-header">
      <h1 className="rv-title">Branch review</h1>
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
  )
}
