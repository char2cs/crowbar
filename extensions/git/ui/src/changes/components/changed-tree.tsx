import { open } from '@crowbar/pane-sdk'
import { useCallback, useMemo, useState } from 'react'
import { changedRows } from '../lib/changed-rows'
import { toggleMember } from '../lib/toggle-member'
import type { ChangesStatus } from '../types/changes-status'
import type { ViewedMarks } from '../types/viewed-marks'
import type { ViewedToggle } from '../types/viewed-toggle'
import { ChangedTreeRow } from './changed-tree-row'

interface ChangedTreeProps {
  status: ChangesStatus
  viewed: ViewedMarks
  toggle: ViewedToggle
  compact: boolean
}

export function ChangedTree({ status, viewed, toggle, compact }: ChangedTreeProps) {
  const [folded, setFolded] = useState<ReadonlySet<string>>(new Set())
  const rows = useMemo(() => changedRows(status, viewed, folded), [status, viewed, folded])
  const onFold = useCallback((path: string) => setFolded((held) => toggleMember(held, path)), [])
  const onOpen = useCallback((path: string) => open('review', { path }), [])
  return (
    <div className="ch-tree">
      {rows.map((row) => (
        <ChangedTreeRow
          key={`${row.kind}:${row.kind === 'file' ? row.file.path : row.path}`}
          row={row}
          compact={compact}
          toggle={toggle}
          onOpen={onOpen}
          onFold={onFold}
        />
      ))}
    </div>
  )
}
