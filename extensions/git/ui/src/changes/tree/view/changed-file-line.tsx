import { File } from '@phosphor-icons/react'
import { ICON_ROW } from '@/changes/tree/status/icon-size'
import { statusLetter, statusTone } from '@/changes/tree/status/status-appearance'
import type { ChangedFileRow } from '@/changes/tree/model/changed-file-row'
import { RowCounts } from './row-counts'

interface ChangedFileLineProps {
  row: ChangedFileRow
  compact: boolean
  onOpen(path: string): void
}

export function ChangedFileLine({ row, compact, onOpen }: ChangedFileLineProps) {
  const { file } = row
  const tone = row.viewed ? 'muted' : statusTone(file.status)
  return (
    <button type="button" className="ch-body" title={file.path} onClick={() => onOpen(file.path)}>
      <File size={ICON_ROW} className="ch-glyph" aria-hidden />
      <span className="ch-name" data-tone={tone}>
        {row.name}
      </span>
      <span className="ch-letter" data-tone={tone}>
        {statusLetter(file.status)}
      </span>
      <RowCounts added={file.added} deleted={file.deleted} compact={compact} />
      {row.threads > 0 && <span className="ch-threads">{row.threads}</span>}
    </button>
  )
}
