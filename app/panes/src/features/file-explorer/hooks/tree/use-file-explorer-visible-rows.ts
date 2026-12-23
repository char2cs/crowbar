import { useEffect, useMemo, type RefObject } from 'react'
import { useVirtualizer, type Virtualizer } from '@tanstack/react-virtual'
import { fileOpenBenchmark } from '@/features/editor/lib/file-open-benchmark'
import { FILE_TREE_DENSITY_CONFIG } from '@/features/file-explorer/lib/row/file-tree-density'
import { buildVisibleFileTreeRows } from '@/features/file-explorer/lib/row/visible-file-tree-rows'
import { useFileTreeStore } from '@/features/file-explorer/file-explorer-tree-store'
import type { VisibleFileTreeRow } from '@/features/file-explorer/lib/row/visible-file-tree-row'
import type { FileEntry } from '@/features/file-system/file-entry'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

interface UseFileExplorerVisibleRowsOptions {
  wsId: string
  files: FileEntry[]
  activePath?: string
  containerRef: RefObject<HTMLDivElement | null>
  expandedPathsOverride?: ReadonlySet<string>
}

const ROW_OVERSCAN = 8

interface RectSize {
  width: number
  height: number
}

type RowVirtualizer = Virtualizer<HTMLDivElement, Element>

class DeferredRectReporter {
  private pending: RectSize | null = null

  constructor(private readonly report: (rect: RectSize) => void) {}

  deliver(rect: RectSize): void {
    if (document.documentElement.hasAttribute('data-pane-resizing')) {
      this.pending = rect
      return
    }
    this.report(rect)
    this.pending = null
  }

  flush(): void {
    if (!this.pending) return
    this.report(this.pending)
    this.pending = null
  }
}

function roundedRect({ width, height }: RectSize): RectSize {
  return { width: Math.round(width), height: Math.round(height) }
}

function observeContainerRect(
  instance: RowVirtualizer,
  report: (rect: RectSize) => void,
): (() => void) | undefined {
  const element = instance.scrollElement
  if (!element) return
  const reporter = new DeferredRectReporter(report)
  const observer = new ResizeObserver(([entry]) => reporter.deliver(roundedRect(entry.contentRect)))
  observer.observe(element)
  report(roundedRect(element.getBoundingClientRect()))
  const flush = () => reporter.flush()
  window.addEventListener('pane-resize-end', flush)
  return () => {
    observer.disconnect()
    window.removeEventListener('pane-resize-end', flush)
  }
}

function scrollActiveRowIntoView(
  activePath: string | undefined,
  visibleRows: VisibleFileTreeRow[],
  rowVirtualizer: RowVirtualizer,
): void {
  if (!activePath) return
  if (fileOpenBenchmark.has(activePath)) fileOpenBenchmark.mark(activePath, 'visible-rows-sync')
  const index = visibleRows.findIndex((row) => row.file.path === activePath)
  if (index < 0) return
  if (fileOpenBenchmark.has(activePath)) {
    fileOpenBenchmark.mark(activePath, 'visible-row-found', `index=${index}`)
  }
  rowVirtualizer.scrollToIndex(index, { align: 'auto' })
}

export function useFileExplorerVisibleRows({
  wsId,
  files,
  activePath,
  containerRef,
  expandedPathsOverride,
}: UseFileExplorerVisibleRowsOptions) {
  const expandedPaths = useFileTreeStore((state) => state.getExpandedPaths(wsId))
  const compactFolders = useSettingsStore((state) => state.settings.compactFoldersInFileTree)
  const density = useSettingsStore((state) => state.settings.fileTreeDensity)
  const rowHeight = FILE_TREE_DENSITY_CONFIG[density].rowHeight

  const visibleRows = useMemo(
    () =>
      buildVisibleFileTreeRows(files, expandedPathsOverride ?? expandedPaths, { compactFolders }),
    [compactFolders, expandedPaths, expandedPathsOverride, files],
  )

  const rowVirtualizer = useVirtualizer({
    count: visibleRows.length,
    estimateSize: () => rowHeight,
    getScrollElement: () => containerRef.current,
    overscan: ROW_OVERSCAN,
    observeElementRect: observeContainerRect,
  })

  useEffect(
    () => scrollActiveRowIntoView(activePath, visibleRows, rowVirtualizer),
    [activePath, rowVirtualizer, visibleRows],
  )

  return { visibleRows, rowVirtualizer }
}
