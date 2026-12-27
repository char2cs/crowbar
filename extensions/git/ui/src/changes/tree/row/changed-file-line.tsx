import { File } from '@phosphor-icons/react'
import { ICON_ROW } from '@/changes/tree/icon-size'
import { statusLetter, statusTone } from '@/listing/status/status-appearance'
import type { ChangedFileRow } from '@/changes/tree/node/changed-file-row'
import { RowCounts } from './row-counts'

interface ChangedFileLineProps {
  row: ChangedFileRow
  viewed: boolean
  threads: number
  compact: boolean
  onOpen(path: string): void
}

export function ChangedFileLine({ row, viewed, threads, compact, onOpen }: ChangedFileLineProps) {
  const { label, file } = row.entry
  const tone = statusTone(file.status)
  return (
    <button type="button" className="ch-body" title={file.path} onClick={() => onOpen(file.path)}>
      <span className="ch-icon">
        <File size={ICON_ROW} aria-hidden />
      </span>
      <span className="ch-label">
        <span className="ch-name" data-tone={viewed ? 'muted' : tone}>
          {label}
        </span>
        <span className="ch-letter" data-tone={tone}>
          {statusLetter(file.status)}
        </span>
      </span>
      <RowCounts added={file.additions} deleted={file.deletions} compact={compact} />
      {threads > 0 && <span className="ch-threads">{threads}</span>}
    </button>
  )
}
