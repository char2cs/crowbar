import { GitBranch } from '@phosphor-icons/react'
import { ICON_HEADER } from '@/changes/tree/status/icon-size'

interface BranchPillProps {
  branch: string
  parent: string | null
}

export function BranchPill({ branch, parent }: BranchPillProps) {
  return (
    <div className="ch-pill">
      <GitBranch size={ICON_HEADER} className="ch-glyph" aria-hidden />
      <span className="ch-pill-branch">{branch}</span>
      {Boolean(parent) && (
        <span className="ch-pill-parent">
          <span aria-hidden>→</span>
          <span className="ch-pill-branch">{parent}</span>
        </span>
      )}
    </div>
  )
}
