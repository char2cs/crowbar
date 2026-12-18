import type { Virtualizer } from '@tanstack/react-virtual'
import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type Dispatch,
  type RefObject,
  type SetStateAction,
} from 'react'
import { useDebounce } from '@/hooks/use-debounce'
import {
  computeFileTreeSearchHits,
  filterFileTreeForFffHits,
} from '@/features/file-explorer/lib/search/file-tree-search-hits'
import type { VisibleFileTreeRow } from '@/features/file-explorer/lib/row/visible-file-tree-row'
import { useFileTreeStore } from '@/features/file-explorer/stores/file-explorer-tree-store'
import type { FileEntry } from '@/features/file-system/types/file-entry'
import type { TreeSearch } from './tree-search'

const SEARCH_DEBOUNCE_MS = 80

type ContainerRef = RefObject<HTMLDivElement | null>

interface UseTreeSearchOptions {
  workspaceId: string | null
  filteredFiles: FileEntry[]
  containerRef: ContainerRef
}

interface UseTreeSearchNavigationOptions {
  search: TreeSearch
  visibleRows: VisibleFileTreeRow[]
  rowVirtualizer: Pick<Virtualizer<HTMLDivElement, Element>, 'scrollToIndex'>
  keyboardPath: string | undefined
  setFocusedPath: (path: string) => void
}

function focusAndSelect(input: HTMLInputElement | null): void {
  input?.focus()
  input?.select()
}

function createOpenSearchShortcut(container: ContainerRef, open: () => void) {
  return (e: KeyboardEvent) => {
    if (e.defaultPrevented) return
    const isFindShortcut = (e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'f'
    if (!isFindShortcut) return
    const rect = container.current?.getBoundingClientRect()
    const isHidden = !rect || rect.width === 0 || rect.height === 0
    if (isHidden) return
    e.preventDefault()
    open()
  }
}

function syncExpansion(
  wsId: string,
  query: string,
  files: FileEntry[],
  saved: RefObject<Set<string> | null>,
): void {
  const store = useFileTreeStore.getState()
  if (query.trim()) {
    saved.current ??= new Set(store.getExpandedPaths(wsId))
    store.expandAll(wsId, files)
    return
  }
  if (!saved.current) return
  store.setExpandedPaths(wsId, saved.current)
  saved.current = null
}

interface DisplayedFilesInput {
  isActive: boolean
  showResult: boolean
  resultFiles: FileEntry[]
  filteredFiles: FileEntry[]
}

function displayedFilesFor({
  isActive,
  showResult,
  resultFiles,
  filteredFiles,
}: DisplayedFilesInput): FileEntry[] {
  if (showResult) return resultFiles
  return isActive ? [] : filteredFiles
}

interface FocusOnOpenInput {
  isOpen: boolean
  inputRef: RefObject<HTMLInputElement | null>
}

function useFocusOnOpen({ isOpen, inputRef }: FocusOnOpenInput): void {
  useEffect(() => {
    if (!isOpen) return
    const rafId = requestAnimationFrame(() => focusAndSelect(inputRef.current))
    return () => cancelAnimationFrame(rafId)
  }, [isOpen, inputRef])
}

function useSearchOpeners(containerRef: ContainerRef, setOpen: Dispatch<SetStateAction<boolean>>) {
  useEffect(() => {
    const open = () => setOpen(true)
    window.addEventListener('file-tree-open-search', open)
    return () => window.removeEventListener('file-tree-open-search', open)
  }, [setOpen])

  useEffect(() => {
    const handleGlobalKeyDown = createOpenSearchShortcut(containerRef, () => setOpen(true))
    document.addEventListener('keydown', handleGlobalKeyDown)
    return () => document.removeEventListener('keydown', handleGlobalKeyDown)
  }, [containerRef, setOpen])
}

function useSearchResults(filteredFiles: FileEntry[], query: string, debouncedQuery: string) {
  const isActive = query.trim().length > 0
  const isSearching = isActive && query.trim() !== debouncedQuery.trim()
  const result = useMemo(
    () =>
      filterFileTreeForFffHits(
        filteredFiles,
        computeFileTreeSearchHits(filteredFiles, debouncedQuery),
      ),
    [filteredFiles, debouncedQuery],
  )
  const showResult = isActive && !isSearching
  const displayedFiles = useMemo(
    () => displayedFilesFor({ isActive, showResult, resultFiles: result.files, filteredFiles }),
    [showResult, isActive, result.files, filteredFiles],
  )
  const displayedExpandedPaths = showResult ? result.expandedPaths : undefined
  return { isActive, isSearching, result, displayedFiles, displayedExpandedPaths }
}

export function useTreeSearch({ workspaceId, filteredFiles, containerRef }: UseTreeSearchOptions) {
  const [isOpen, setOpen] = useState(false)
  const [query, setQuery] = useState('')
  const [debouncedQuery] = useDebounce(query, SEARCH_DEBOUNCE_MS)
  const inputRef = useRef<HTMLInputElement>(null)
  const savedExpandedPathsRef = useRef<Set<string> | null>(null)
  const searchResults = useSearchResults(filteredFiles, query, debouncedQuery)

  useFocusOnOpen({ isOpen, inputRef })
  useSearchOpeners(containerRef, setOpen)
  useEffect(
    () => syncExpansion(workspaceId ?? '', debouncedQuery, filteredFiles, savedExpandedPathsRef),
    [debouncedQuery, filteredFiles, workspaceId],
  )

  const close = useCallback(() => {
    setOpen(false)
    setQuery('')
    containerRef.current?.focus()
  }, [containerRef])

  return {
    isOpen,
    setOpen,
    query,
    setQuery,
    inputRef,
    close,
    ...searchResults,
  }
}

function matchRowIndexes(
  visibleRows: VisibleFileTreeRow[],
  orderedMatchedPaths: string[],
): number[] {
  const rowIndexByPath = new Map(visibleRows.map((row, index) => [row.file.path, index]))
  return orderedMatchedPaths
    .map((path) => rowIndexByPath.get(path))
    .filter((index): index is number => index !== undefined)
}

function nextMatchIndex(matchIndexes: number[], currentIndex: number, direction: 1 | -1): number {
  if (direction > 0) return matchIndexes.find((index) => index > currentIndex) ?? matchIndexes[0]
  const earlier = [...matchIndexes].reverse().find((index) => index < currentIndex)
  return earlier ?? matchIndexes[matchIndexes.length - 1]
}

function useMatchCursor({
  search,
  visibleRows,
  rowVirtualizer,
  keyboardPath,
}: Omit<UseTreeSearchNavigationOptions, 'setFocusedPath'>) {
  const { isActive } = search
  const { matchedPaths, orderedMatchedPaths } = search.result

  const matchIndexes = useMemo(
    () =>
      !isActive || matchedPaths.size === 0 ? [] : matchRowIndexes(visibleRows, orderedMatchedPaths),
    [isActive, matchedPaths, orderedMatchedPaths, visibleRows],
  )

  const onMatch = keyboardPath !== undefined && matchedPaths.has(keyboardPath)
  const snapIndex = matchIndexes.length > 0 && !onMatch ? matchIndexes[0] : null
  const cursorPath = snapIndex === null ? keyboardPath : visibleRows[snapIndex]?.file.path

  useEffect(() => {
    if (snapIndex !== null) rowVirtualizer.scrollToIndex(snapIndex, { align: 'auto' })
  }, [rowVirtualizer, snapIndex])

  return { matchIndexes, cursorPath }
}

export function useTreeSearchNavigation({
  search,
  visibleRows,
  rowVirtualizer,
  keyboardPath,
  setFocusedPath,
}: UseTreeSearchNavigationOptions) {
  const { close } = search
  const { matchIndexes, cursorPath } = useMatchCursor({
    search,
    visibleRows,
    rowVirtualizer,
    keyboardPath,
  })

  const focusRow = useCallback(
    (index: number) => {
      const path = visibleRows[index]?.file.path
      if (!path) return
      setFocusedPath(path)
      rowVirtualizer.scrollToIndex(index, { align: 'auto' })
    },
    [rowVirtualizer, setFocusedPath, visibleRows],
  )

  const navigate = useCallback(
    (direction: 1 | -1) => {
      if (matchIndexes.length === 0) return
      const findCursor = (row: VisibleFileTreeRow) => row.file.path === cursorPath
      const currentIndex = cursorPath ? visibleRows.findIndex(findCursor) : -1
      focusRow(nextMatchIndex(matchIndexes, currentIndex, direction))
    },
    [cursorPath, focusRow, matchIndexes, visibleRows],
  )

  const closeSearch = useCallback(() => {
    if (cursorPath) setFocusedPath(cursorPath)
    close()
  }, [close, cursorPath, setFocusedPath])

  return { cursorPath, navigate, closeSearch }
}
