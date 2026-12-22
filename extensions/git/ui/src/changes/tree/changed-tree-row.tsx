import type { CSSProperties } from 'react'
import type { ChangeRow } from '@/changes/tree/row/change-row'
import type { ViewedToggle } from '@/changes/viewed/viewed-toggle'
import { ChangedFileLine } from './line/changed-file-line'
import { ChangedFolderLine } from './line/changed-folder-line'
import { ViewedBox } from '@/changes/viewed/viewed-box'

const INDENT_STEP_PX = 14

interface ChangedTreeRowProps {
  row: ChangeRow
  compact: boolean
  toggle: ViewedToggle
  onOpen(path: string): void
  onFold(path: string): void
}

export function ChangedTreeRow({ row, compact, toggle, onOpen, onFold }: ChangedTreeRowProps) {
  const indent: CSSProperties = { paddingLeft: row.depth * INDENT_STEP_PX }
  return (
    <div className="ch-row" style={indent}>
      <ViewedBox row={row} toggle={toggle} />
      {row.kind === 'file' ? (
        <ChangedFileLine row={row} compact={compact} onOpen={onOpen} />
      ) : (
        <ChangedFolderLine row={row} onFold={onFold} />
      )}
    </div>
  )
}
