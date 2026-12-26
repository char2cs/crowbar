import type { CSSProperties } from 'react'
import type { ChangeRow } from '@/changes/tree/node/change-row'
import type { ViewedToggle } from '@/changes/viewed/viewed-toggle'
import { ChangedFileLine } from './row/changed-file-line'
import { ChangedFolderLine } from './row/changed-folder-line'
import { ViewedBox } from '@/changes/viewed/viewed-box'

const BASE_PADDING_PX = 6

const INDENT_STEP_PX = 14

const GUIDE_OFFSET_PX = 12

interface ChangedTreeRowProps {
  row: ChangeRow
  compact: boolean
  toggle: ViewedToggle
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

export function ChangedTreeRow({ row, compact, toggle, onOpen, onFold }: ChangedTreeRowProps) {
  const indent: CSSProperties = { paddingLeft: BASE_PADDING_PX + row.depth * INDENT_STEP_PX }
  return (
    <div className="ch-row" style={indent}>
      {guidesOf(row.depth)}
      <ViewedBox row={row} toggle={toggle} />
      {row.kind === 'file' ? (
        <ChangedFileLine row={row} compact={compact} onOpen={onOpen} />
      ) : (
        <ChangedFolderLine row={row} onFold={onFold} />
      )}
    </div>
  )
}
