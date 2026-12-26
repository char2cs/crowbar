import { File } from '@phosphor-icons/react'
import { ICON_ROW } from '@/changes/tree/status/icon-size'
import { statusLetter, statusTone } from '@/changes/tree/status/status-appearance'
import type { ChangedFileRow } from '@/changes/tree/node/changed-file-row'
import { RowCounts } from './row-counts'

interface ChangedFileLineProps {
  row: ChangedFileRow
  compact: boolean
  onOpen(path: string): void
}

export function ChangedFileLine({ row, compact, onOpen }: ChangedFileLineProps) {
  const { file } = row
  const tone = statusTone(file.status)
  return (
    <button type="button" className="ch-body" title={file.path} onClick={() => onOpen(file.path)}>
      <span className="ch-icon">
        <File size={ICON_ROW} aria-hidden />
      </span>
      <span className="ch-label">
        <span className="ch-name" data-tone={row.viewed ? 'muted' : tone}>
          {row.name}
        </span>
        <span className="ch-letter" data-tone={tone}>
          {statusLetter(file.status)}
        </span>
      </span>
      <RowCounts added={file.added} deleted={file.deleted} compact={compact} />
      {row.threads > 0 && <span className="ch-threads">{row.threads}</span>}
    </button>
  )
}
