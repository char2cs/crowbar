import { CaretDown, CaretRight, Folder } from '@phosphor-icons/react'
import { ICON_CARET, ICON_ROW } from '@/changes/tree/status/icon-size'
import type { ChangedFolderRow } from '@/changes/tree/model/changed-folder-row'

interface ChangedFolderLineProps {
  row: ChangedFolderRow
  onFold(path: string): void
}

export function ChangedFolderLine({ row, onFold }: ChangedFolderLineProps) {
  const Caret = row.expanded ? CaretDown : CaretRight
  return (
    <button
      type="button"
      className="ch-body"
      aria-expanded={row.expanded}
      onClick={() => onFold(row.path)}
    >
      <Caret size={ICON_CARET} className="ch-glyph" aria-hidden />
      <Folder size={ICON_ROW} className="ch-glyph" aria-hidden />
      <span className="ch-name">{row.label}</span>
      <span className="ch-tally" data-tone="muted">{`${row.viewed}/${row.marks.length}`}</span>
    </button>
  )
}
