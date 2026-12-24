import { open } from '@crowbar/pane-sdk'
import { useCallback, useMemo, useState } from 'react'
import { revealParams } from '@/review/session/reveal-params'
import { changedRows } from '@/changes/tree/changed-rows'
import { toggleMember } from '@/changes/tree/toggle-member'
import type { ChangesStatus } from '@/changes/feed/changes-status'
import type { ViewedMarks } from '@/changes/viewed/viewed-marks'
import type { ViewedToggle } from '@/changes/viewed/viewed-toggle'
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
  const onOpen = useCallback((path: string) => open('review', revealParams(path)), [])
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
