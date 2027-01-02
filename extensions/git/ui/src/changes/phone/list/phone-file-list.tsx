import { open } from '@crowbar/pane-sdk'
import { useMemo } from 'react'
import type { MergeCardState } from '@/changes/merge/card/merge-card-state'
import type { ListedFile } from '@/listing/listed-file'
import { revealParams } from '@/review/session/reveal-params'
import { VirtualRows } from '@/rows/virtual-rows'
import { isViewed } from '@/viewed/file-signature'
import type { ViewedMarks } from '@/viewed/viewed-marks'
import { PhoneFileRow } from './phone-file-row'
import { phoneRows } from './phone-rows'

interface PhoneFileListProps {
  files: readonly ListedFile[]
  threads: Readonly<Record<string, number>>
  marks: ViewedMarks
  ticks: MergeCardState | null
}

const NONE: readonly ListedFile[] = []

function useRows(files: readonly ListedFile[], ticks: MergeCardState | null) {
  const uncommitted = ticks?.uncommitted.files ?? NONE
  const rows = useMemo(() => phoneRows(files, uncommitted), [files, uncommitted])
  const reviewed = useMemo(() => new Set(files.map((file) => file.path)), [files])
  const pickable = useMemo(() => new Set(uncommitted.map((file) => file.path)), [uncommitted])
  return { rows, reviewed, pickable }
}

function tickOf(ticks: MergeCardState | null, pickable: ReadonlySet<string>, path: string) {
  if (ticks === null) return 'none'
  if (!pickable.has(path)) return 'space'
  return ticks.skipped.has(path) ? 'off' : 'on'
}

export function PhoneFileList({ files, threads, marks, ticks }: PhoneFileListProps) {
  const { rows, reviewed, pickable } = useRows(files, ticks)
  const tickPath = (path: string) => ticks?.togglePath(path)
  const openPath = (path: string) => {
    if (!reviewed.has(path)) return tickPath(path)
    open('review', revealParams(path, Date.now()))
  }
  return (
    <div className="ph-files">
      <VirtualRows count={rows.length}>
        {(index) => (
          <PhoneFileRow
            key={rows[index].path}
            file={rows[index]}
            threads={threads[rows[index].path] ?? 0}
            viewed={isViewed(marks, rows[index])}
            tick={tickOf(ticks, pickable, rows[index].path)}
            onOpen={openPath}
            onTick={tickPath}
          />
        )}
      </VirtualRows>
    </div>
  )
}
