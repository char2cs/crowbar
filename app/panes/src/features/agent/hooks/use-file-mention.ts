import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { fetchFileTree } from '@/features/files/lib/file-tree-api'
import type { AppFile } from '@/features/file-system/types/app-file'

export interface MentionItem {
  id: string
  insertText: string
  description: string
  name: string
  dir: string
  isDir: boolean
}

const MAX_ITEMS = 50

function splitQuery(query: string): { dir: string; name: string } {
  const slash = query.lastIndexOf('/')
  return slash < 0
    ? { dir: '', name: query }
    : { dir: query.slice(0, slash), name: query.slice(slash + 1) }
}

const itemOf = (file: AppFile): MentionItem => ({
  id: file.path,
  insertText: file.isDir ? `@${file.path}/` : `@${file.path} `,
  description: file.isDir ? 'Folder' : '',
  name: file.name,
  dir: file.path.slice(0, file.path.length - file.name.length),
  isDir: file.isDir === true,
})

type Listing = { dir: string; files: AppFile[] }

function listingItems(listing: Listing | null, dir: string, name: string): MentionItem[] {
  if (listing?.dir !== dir) return []
  const typed = name.toLowerCase()
  return listing.files
    .filter((file) => file.name.toLowerCase().includes(typed))
    .slice(0, MAX_ITEMS)
    .map(itemOf)
}

function fetchListing(wsId: string, dir: string, show: (listing: Listing) => void): () => void {
  let current = true
  fetchFileTree(wsId, dir || undefined)
    .then((files) => current && show({ dir, files }))
    .catch(() => current && show({ dir, files: [] }))
  return () => {
    current = false
  }
}

function useMentionItems(wsId: string, shownDir: string | null, name: string): MentionItem[] {
  const [listing, setListing] = useState<Listing | null>(null)

  useEffect(() => {
    if (shownDir === null) return
    return fetchListing(wsId, shownDir, setListing)
  }, [wsId, shownDir])

  return useMemo(
    () => (shownDir === null ? [] : listingItems(listing, shownDir, name)),
    [listing, shownDir, name],
  )
}

export function useFileMention(wsId: string) {
  const [query, setQuery] = useState<string | null>(null)
  const [open, setOpen] = useState(false)
  const [selected, setSelected] = useState(0)
  const { dir, name } = splitQuery(query ?? '')
  const items = useMentionItems(wsId, open ? dir : null, name)
  const typingRef = useRef(false)
  const openAtTop = useCallback(() => {
    setOpen(true)
    setSelected(0)
  }, [])
  const noteQuery = useCallback(
    (next: string | null) => {
      const was = typingRef.current
      typingRef.current = next !== null
      if (next === null && !was) return
      setQuery(next)
      if (next !== null && !was) return openAtTop()
      if (next === null) setOpen(false)
    },
    [openAtTop],
  )

  const shown = Math.min(selected, Math.max(0, items.length - 1))
  const move = useCallback(
    (direction: 1 | -1) =>
      setSelected((current) => (current + direction + items.length) % Math.max(1, items.length)),
    [items.length],
  )
  const close = useCallback(() => setOpen(false), [])
  const accept = useCallback((item: Pick<MentionItem, 'insertText'>) => {
    setOpen(item.insertText.endsWith('/'))
    setSelected(0)
    return item.insertText
  }, [])
  const highlighted = open ? items[shown] : undefined
  return { open, items, selected: shown, highlighted, query: name, noteQuery, close, move, accept }
}
