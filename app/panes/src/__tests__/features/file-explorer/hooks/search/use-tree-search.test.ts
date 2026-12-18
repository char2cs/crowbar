import { act, renderHook } from '@testing-library/react'
import { createRef } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  useTreeSearch,
  useTreeSearchNavigation,
} from '@/features/file-explorer/hooks/search/use-tree-search'
import type { VisibleFileTreeRow } from '@/features/file-explorer/lib/row/visible-file-tree-row'
import { useFileTreeStore } from '@/features/file-explorer/stores/file-explorer-tree-store'
import type { FileEntry } from '@/features/file-system/types/file-entry'

const SEARCH_SETTLE_MS = 100

const files: FileEntry[] = [
  { name: 'a.ts', path: 'a.ts', isDir: false },
  { name: 'b.ts', path: 'b.ts', isDir: false },
  { name: 'c.ts', path: 'c.ts', isDir: false },
]

beforeEach(() => {
  vi.useFakeTimers()
  useFileTreeStore.setState({ expandedPathsByWorkspace: {}, selectedFiles: new Set() })
})

afterEach(() => vi.useRealTimers())

function mountSearch() {
  const containerRef = createRef<HTMLDivElement>()
  return renderHook(() =>
    useTreeSearch({ workspaceId: 'ws-1', filteredFiles: files, containerRef }),
  )
}

function settle(): void {
  act(() => vi.advanceTimersByTime(SEARCH_SETTLE_MS))
}

describe('useTreeSearch', () => {
  it('shows every file until a query is typed', () => {
    const { result } = mountSearch()

    expect(result.current.isActive).toBe(false)
    expect(result.current.displayedFiles).toEqual(files)
  })

  it('shows nothing while a new query is still settling, then the matches', () => {
    const { result } = mountSearch()

    act(() => result.current.setQuery('b'))
    expect(result.current.isSearching).toBe(true)
    expect(result.current.displayedFiles).toEqual([])

    settle()
    expect(result.current.isSearching).toBe(false)
    expect(result.current.displayedFiles.map((f) => f.path)).toEqual(['b.ts'])
  })

  it('clears the query and closes on close()', () => {
    const { result } = mountSearch()
    act(() => result.current.setOpen(true))
    act(() => result.current.setQuery('b'))

    act(() => result.current.close())

    expect(result.current.isOpen).toBe(false)
    expect(result.current.query).toBe('')
  })

  it('opens on the file-tree-open-search event', () => {
    const { result } = mountSearch()

    act(() => void window.dispatchEvent(new Event('file-tree-open-search')))

    expect(result.current.isOpen).toBe(true)
  })

  it('restores the expansion it had before the search once the query is cleared', () => {
    const tree: FileEntry[] = [
      { name: 'src', path: 'src', isDir: true, children: [{ name: 'x.ts', path: 'src/x.ts' }] },
    ]
    const containerRef = createRef<HTMLDivElement>()
    const { result } = renderHook(() =>
      useTreeSearch({ workspaceId: 'ws-1', filteredFiles: tree, containerRef }),
    )

    act(() => result.current.setQuery('x'))
    settle()
    expect(useFileTreeStore.getState().isExpanded('ws-1', 'src')).toBe(true)

    act(() => result.current.setQuery(''))
    settle()
    expect(useFileTreeStore.getState().isExpanded('ws-1', 'src')).toBe(false)
  })
})

const rows: VisibleFileTreeRow[] = files.map((file) => ({ file }) as VisibleFileTreeRow)

function mountNavigation(query: string, keyboardPath?: string) {
  const search = mountSearch()
  act(() => search.result.current.setQuery(query))
  settle()
  const scrollToIndex = vi.fn()
  const setFocusedPath = vi.fn()
  const nav = renderHook(() =>
    useTreeSearchNavigation({
      search: search.result.current,
      visibleRows: rows,
      rowVirtualizer: { scrollToIndex },
      keyboardPath,
      setFocusedPath,
    }),
  )
  return { nav, scrollToIndex, setFocusedPath }
}

describe('useTreeSearchNavigation', () => {
  it('puts the cursor on the first match when it is not on one', () => {
    const { nav, scrollToIndex } = mountNavigation('.ts', undefined)

    expect(nav.result.current.cursorPath).toBe('a.ts')
    expect(scrollToIndex).toHaveBeenCalledWith(0, { align: 'auto' })
  })

  it.each([
    { direction: 1 as const, from: 'a.ts', to: 'b.ts' },
    { direction: 1 as const, from: 'c.ts', to: 'a.ts' },
    { direction: -1 as const, from: 'b.ts', to: 'a.ts' },
    { direction: -1 as const, from: 'a.ts', to: 'c.ts' },
  ])('moves $direction from $from to $to, wrapping at the ends', ({ direction, from, to }) => {
    const { nav, setFocusedPath } = mountNavigation('.ts', from)

    act(() => nav.result.current.navigate(direction))

    expect(setFocusedPath).toHaveBeenCalledWith(to)
  })

  it('does nothing when there are no matches', () => {
    const { nav, setFocusedPath } = mountNavigation('zzz', 'a.ts')

    act(() => nav.result.current.navigate(1))

    expect(setFocusedPath).not.toHaveBeenCalled()
  })

  it('keeps focus on the cursor row when the search closes', () => {
    const { nav, setFocusedPath } = mountNavigation('b', 'b.ts')

    act(() => nav.result.current.closeSearch())

    expect(setFocusedPath).toHaveBeenCalledWith('b.ts')
  })
})
