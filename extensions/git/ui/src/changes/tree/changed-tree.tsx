import { open } from '@crowbar/pane-sdk'
import { useCallback, useMemo, useState } from 'react'
import { arrangeFolder } from '@/changes/tree/folder/arrange-folder'
import type { ChangedFolder } from '@/changes/tree/folder/changed-folder'
import { countViewed } from '@/changes/tree/folder/count-viewed'
import { buildFolderTree } from '@/changes/tree/folder/folder-tree'
import { marksUnder } from '@/changes/tree/folder/marks-under'
import type { ChangeRow } from '@/changes/tree/node/change-row'
import { changedRows } from '@/changes/tree/changed-rows'
import { toggleMember } from '@/changes/tree/toggle-member'
import type { ListedFile } from '@/listing/listed-file'
import { revealParams } from '@/review/session/reveal-params'
import { VirtualRows } from '@/rows/virtual-rows'
import { isViewed, markOf } from '@/viewed/file-signature'
import type { ViewedChange } from '@/viewed/viewed-change'
import type { ViewedMarks } from '@/viewed/viewed-marks'
import { ChangedTreeRow } from './changed-tree-row'

interface ChangedTreeProps {
  files: readonly ListedFile[]
  threads: Readonly<Record<string, number>>
  marks: ViewedMarks
  compact: boolean
  onView(change: ViewedChange): void
}

function openInReview(path: string): void {
  open('review', revealParams(path, Date.now()))
}

function marksOf(row: ChangeRow) {
  return row.kind === 'folder' ? marksUnder(row.folder) : [markOf(row.entry.file)]
}

function useFolded(files: readonly ListedFile[]) {
  const [folded, setFolded] = useState<ReadonlySet<string>>(new Set())
  const root = useMemo(() => arrangeFolder(buildFolderTree(files)), [files])
  const rows = useMemo(() => changedRows(root, folded), [root, folded])
  const onFold = useCallback((path: string) => setFolded((held) => toggleMember(held, path)), [])
  return { root, rows, onFold }
}

function useViewedCounts(root: ChangedFolder, marks: ViewedMarks) {
  const counts = useMemo(() => countViewed(root, marks), [root, marks])
  return (row: ChangeRow): { viewed: number; total: number } => {
    if (row.kind === 'file') return { viewed: Number(isViewed(marks, row.entry.file)), total: 1 }
    return { viewed: counts.get(row.folder) ?? 0, total: row.folder.total }
  }
}

export function ChangedTree({ files, threads, marks, compact, onView }: ChangedTreeProps) {
  const { root, rows, onFold } = useFolded(files)
  const countsOf = useViewedCounts(root, marks)
  const toggle = (row: ChangeRow) => {
    const { viewed, total } = countsOf(row)
    onView({ marks: marksOf(row), viewed: viewed < total })
  }
  return (
    <div className="ch-tree">
      <VirtualRows count={rows.length}>
        {(index) => (
          <ChangedTreeRow
            key={`${rows[index].kind}:${rows[index].path}`}
            row={rows[index]}
            {...countsOf(rows[index])}
            threads={threads[rows[index].path] ?? 0}
            compact={compact}
            onToggle={toggle}
            onOpen={openInReview}
            onFold={onFold}
          />
        )}
      </VirtualRows>
    </div>
  )
}
