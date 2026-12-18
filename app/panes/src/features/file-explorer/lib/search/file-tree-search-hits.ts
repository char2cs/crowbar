import type { FileEntry } from '@/features/file-system/types/file-entry'
import type { FileTreeSearchHit } from './file-tree-search-hit'
import type { FilterFileTreeForSearchResult } from './filter-file-tree-for-search-result'

interface HitFilter {
  hitPathSet: Set<string>
  expandedPaths: Set<string>
  matchedPaths: Set<string>
  matchedTreePathByHitPath: Map<string, string>
}

function normalizeSearchPath(path: string): string {
  const normalized = path.replace(/\\/g, '/')
  if (normalized === '/') return normalized
  return normalized.replace(/\/+$/g, '')
}

function collectHits(items: FileEntry[], query: string): FileTreeSearchHit[] {
  return items.flatMap((item) => {
    if (item.isNewItem || item.isEditing) return []
    return [
      ...(item.name.toLowerCase().includes(query) ? [{ path: item.path }] : []),
      ...(item.children ? collectHits(item.children, query) : []),
    ]
  })
}

export function computeFileTreeSearchHits(files: FileEntry[], query: string): FileTreeSearchHit[] {
  const q = query.trim().toLowerCase()
  if (!q) return []
  return collectHits(files, q)
}

function filterItem(item: FileEntry, filter: HitFilter): FileEntry[] {
  const matchingChildren = item.children ? filterItems(item.children, filter) : []
  const normalizedPath = normalizeSearchPath(item.path)
  const isMatch = filter.hitPathSet.has(normalizedPath)
  if (!isMatch && matchingChildren.length === 0) return []

  if (isMatch) {
    filter.matchedPaths.add(item.path)
    filter.matchedTreePathByHitPath.set(normalizedPath, item.path)
  }
  if (item.isDir && matchingChildren.length > 0) filter.expandedPaths.add(item.path)

  return [{ ...item, children: matchingChildren.length > 0 ? matchingChildren : item.children }]
}

function filterItems(items: FileEntry[], filter: HitFilter): FileEntry[] {
  return items.flatMap((item) => filterItem(item, filter))
}

function orderMatchedPaths(hitPaths: string[], treePathByHitPath: Map<string, string>): string[] {
  const treePaths = hitPaths
    .map((hitPath) => treePathByHitPath.get(hitPath))
    .filter((treePath): treePath is string => Boolean(treePath))
  return Array.from(new Set(treePaths))
}

export function filterFileTreeForFffHits(
  files: FileEntry[],
  hits: readonly FileTreeSearchHit[],
): FilterFileTreeForSearchResult {
  const hitPaths = hits.map((hit) => normalizeSearchPath(hit.path))
  const filter: HitFilter = {
    hitPathSet: new Set(hitPaths),
    expandedPaths: new Set<string>(),
    matchedPaths: new Set<string>(),
    matchedTreePathByHitPath: new Map<string, string>(),
  }
  const filteredFiles = filter.hitPathSet.size === 0 ? [] : filterItems(files, filter)

  return {
    files: filteredFiles,
    expandedPaths: filter.expandedPaths,
    matchedPaths: filter.matchedPaths,
    orderedMatchedPaths: orderMatchedPaths(hitPaths, filter.matchedTreePathByHitPath),
    matchCount: filter.matchedPaths.size,
  }
}
