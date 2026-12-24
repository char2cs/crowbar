import '@/features/file-explorer/styles/file-explorer-tree.css'
import { useEffect, useMemo, useRef, type CSSProperties } from 'react'
import { useVirtualizer, type VirtualItem } from '@tanstack/react-virtual'
import { TOUCH_ROW_METRICS } from '@/components/sidebar/row/row-metrics'
import {
  computeFileTreeSearchHits,
  filterFileTreeForFffHits,
} from '@/features/file-explorer/lib/search/file-tree-search-hits'
import { buildVisibleFileTreeRows } from '@/features/file-explorer/lib/row/visible-file-tree-rows'
import type { NativeFiles } from '@/features/window/native-chrome/screen/native-files'
import type { NativeFilesEntry } from '@/features/window/native-chrome/screen/native-files-entry'
import { MobileFilesRow } from './mobile-files-row'

const OVERSCAN = 10

const rowSlotStyle = (item: VirtualItem): CSSProperties => ({
  top: item.start,
  height: item.size,
})

function emptyMessage({ loading, query }: { loading: boolean; query: string }): string {
  if (loading) return 'Loading files…'
  const trimmed = query.trim()
  return trimmed ? `No files match “${trimmed}”` : 'No files'
}

function useVisibleRows(snapshot: NativeFiles, query: string) {
  return useMemo(() => {
    const searching = query.trim() !== ''
    const result = searching
      ? filterFileTreeForFffHits(snapshot.files, computeFileTreeSearchHits(snapshot.files, query))
      : null
    const rows = buildVisibleFileTreeRows(
      result?.files ?? snapshot.files,
      result?.expandedPaths ?? new Set(snapshot.expanded),
      { compactFolders: snapshot.compactFolders && !searching },
    )
    return rows as Array<(typeof rows)[number] & { file: NativeFilesEntry }>
  }, [snapshot, query])
}

function useRowVirtualizer(rowCount: number, activeIndex: number) {
  const scrollRef = useRef<HTMLDivElement>(null)
  const virtualizer = useVirtualizer({
    count: rowCount,
    estimateSize: () => TOUCH_ROW_METRICS.height,
    getScrollElement: () => scrollRef.current,
    overscan: OVERSCAN,
  })
  useEffect(() => {
    if (activeIndex >= 0) virtualizer.scrollToIndex(activeIndex, { align: 'auto' })
  }, [activeIndex, virtualizer])
  return { scrollRef, virtualizer }
}

export function MobileFilesList({ snapshot, query }: { snapshot: NativeFiles; query: string }) {
  const rows = useVisibleRows(snapshot, query)
  const activeIndex = rows.findIndex((row) => row.file.path === snapshot.activePath)
  const { scrollRef, virtualizer } = useRowVirtualizer(rows.length, activeIndex)

  if (rows.length === 0) {
    const text = emptyMessage({ loading: snapshot.loading, query })
    return (
      <p className="px-4 pt-6 text-center text-[length:calc(15px*var(--app-ui-scale))] text-muted-foreground">
        {text}
      </p>
    )
  }

  return (
    <div
      ref={scrollRef}
      role="tree"
      aria-label="Files"
      className="file-tree-touch min-h-0 flex-1 overflow-y-auto pb-[env(safe-area-inset-bottom)] select-none [-webkit-touch-callout:none]"
    >
      <div className="relative w-full" style={{ height: virtualizer.getTotalSize() }}>
        {virtualizer.getVirtualItems().map((item) => (
          <div
            key={rows[item.index].file.path}
            className="absolute inset-x-0"
            style={rowSlotStyle(item)}
          >
            <MobileFilesRow
              row={rows[item.index]}
              previousDepth={rows[item.index - 1]?.depth ?? 0}
              nextDepth={rows[item.index + 1]?.depth ?? 0}
              activePath={snapshot.activePath}
            />
          </div>
        ))}
      </div>
    </div>
  )
}
