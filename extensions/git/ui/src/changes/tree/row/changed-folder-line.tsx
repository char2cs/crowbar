import { Folder, FolderOpen } from '@phosphor-icons/react'
import { ICON_ROW } from '@/changes/tree/icon-size'
import type { ChangedFolderRow } from '@/changes/tree/node/changed-folder-row'

interface ChangedFolderLineProps {
  row: ChangedFolderRow
  viewed: number
  onFold(path: string): void
}

export function ChangedFolderLine({ row, viewed, onFold }: ChangedFolderLineProps) {
  const Glyph = row.expanded ? FolderOpen : Folder
  return (
    <button
      type="button"
      className="ch-body"
      aria-expanded={row.expanded}
      onClick={() => onFold(row.path)}
    >
      <span className="ch-icon">
        <Glyph size={ICON_ROW} aria-hidden />
      </span>
      <span className="ch-label">
        <span className="ch-name">{row.folder.label}</span>
      </span>
      <span className="ch-tally" data-tone="muted">{`${viewed}/${row.folder.total}`}</span>
    </button>
  )
}
