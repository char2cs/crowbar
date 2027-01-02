import { GitBranch } from '@phosphor-icons/react'
import { NO_LISTING } from '@/listing/feed/listing-feed'
import type { Listing } from '@/listing/feed/listing'
import { useBranchStats } from '@/review/pane/use-branch-stats'

interface BranchLineProps {
  branch: string
  listing?: Listing
}

export function BranchLine({ branch, listing = NO_LISTING }: BranchLineProps) {
  const lines = useBranchStats(listing)?.lines
  const changed = lines !== undefined && lines.additions + lines.deletions > 0
  if (branch === '') return null
  return (
    <div className="ph-branch">
      <GitBranch size="1.2em" className="ch-glyph" aria-hidden />
      <span className="ph-branch-name">{branch}</span>
      {changed && (
        <span className="ph-totals">
          <span data-tone="positive">+{lines.additions}</span>
          <span data-tone="negative">−{lines.deletions}</span>
        </span>
      )}
    </div>
  )
}
