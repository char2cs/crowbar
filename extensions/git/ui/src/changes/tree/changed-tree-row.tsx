import type { CSSProperties } from 'react'
import type { ChangeRow } from '@/changes/tree/node/change-row'
import { ChangedFileLine } from './row/changed-file-line'
import { ChangedFolderLine } from './row/changed-folder-line'
import { ViewedBox } from './row/viewed-box'

const BASE_PADDING_PX = 6

const INDENT_STEP_PX = 14

const GUIDE_OFFSET_PX = 12

interface ChangedTreeRowProps {
  row: ChangeRow
  viewed: number
  total: number
  threads: number
  compact: boolean
  onToggle(row: ChangeRow): void
  onOpen(path: string): void
  onFold(path: string): void
}

function guidesOf(depth: number) {
  return Array.from({ length: depth }, (_, level) => (
    <span
      key={level}
      data-guide
      aria-hidden
      className="ch-guide"
      style={{ left: GUIDE_OFFSET_PX + level * INDENT_STEP_PX }}
    />
  ))
}

function RowLine({ row, viewed, threads, compact, onOpen, onFold }: ChangedTreeRowProps) {
  if (row.kind === 'folder') return <ChangedFolderLine row={row} viewed={viewed} onFold={onFold} />
  return (
    <ChangedFileLine
      row={row}
      viewed={viewed > 0}
      threads={threads}
      compact={compact}
      onOpen={onOpen}
    />
  )
}

export function ChangedTreeRow(props: ChangedTreeRowProps) {
  const { row, viewed, total, onToggle } = props
  const indent: CSSProperties = { paddingLeft: BASE_PADDING_PX + row.depth * INDENT_STEP_PX }
  return (
    <div className="ch-row" style={indent}>
      {guidesOf(row.depth)}
      <ViewedBox path={row.path} viewed={viewed} total={total} onToggle={() => onToggle(row)} />
      <RowLine {...props} />
    </div>
  )
}
