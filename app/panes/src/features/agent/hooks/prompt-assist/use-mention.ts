import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { fetchFileTree } from '@/features/files/file-tree-api'
import type { AppFile } from '@/features/file-system/app-file'
import type { ThreadRef } from '@/features/agent/composer/plate/attachments/link/thread-ref'
import { useHostThreads } from '@/features/window/space-rows/host-threads'
import type { HostThread } from '@/features/window/space-rows/host-thread'
import type { MentionItem } from '@/features/agent/hooks/prompt-assist/mention-item'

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

const threadItemOf = ({ id, name, space }: HostThread): MentionItem => ({
  id: `thread:${id}`,
  insertText: name,
  description: '',
  name,
  dir: '',
  isDir: false,
  threadId: id,
  group: `Threads in ${space}`,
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

function useFileItems(wsId: string, shownDir: string | null, name: string) {
  const [listing, setListing] = useState<Listing | null>(null)

  useEffect(() => {
    if (shownDir === null) return
    return fetchListing(wsId, shownDir, setListing)
  }, [wsId, shownDir])

  return useMemo(
    () => ({
      files: shownDir === null ? [] : listingItems(listing, shownDir, name),
      isRead: listing?.dir === shownDir,
    }),
    [listing, shownDir, name],
  )
}

function threadItems(threads: readonly HostThread[], query: string): MentionItem[] {
  const typed = query.toLowerCase()
  const found = threads.filter(({ name }) => name.toLowerCase().includes(typed))
  const spaces = [...new Set(found.map(({ spaceId }) => spaceId))]
  const heldBy = (id: string) => found.filter(({ spaceId }) => spaceId === id)
  return spaces.flatMap((id) => heldBy(id).slice(0, MAX_ITEMS).map(threadItemOf))
}

function useThreadItems(wsId: string, chatId: string, query: string | null): MentionItem[] {
  const threads = useHostThreads(query === null || !wsId ? null : wsId)
  return useMemo(() => {
    if (query === null) return []
    return threadItems(
      threads.filter(({ id }) => id !== chatId),
      query,
    )
  }, [threads, chatId, query])
}

interface Offer {
  query: string
  isOpen: boolean
  threadsOnly: boolean
}

function useItems(wsId: string, chatId: string, { query, isOpen, threadsOnly }: Offer) {
  const { dir, name } = splitQuery(query)
  const { files, isRead } = useFileItems(wsId, isOpen && !threadsOnly && wsId ? dir : null, name)
  const offersThreads = isOpen && (threadsOnly || isRead)
  const threads = useThreadItems(wsId, chatId, offersThreads ? query : null)
  return useMemo(() => [...files, ...threads], [files, threads])
}

const mentionOf = ({ insertText, threadId }: MentionPick): string | ThreadRef =>
  threadId ? { threadId, name: insertText } : insertText

type MentionPick = Pick<MentionItem, 'insertText' | 'threadId'>

function useOffer() {
  const [query, setQuery] = useState<string | null>(null)
  const [isOpen, setOpen] = useState(false)
  const [selected, setSelected] = useState(0)
  const [threadsOnly, setThreadsOnly] = useState(false)
  const typingRef = useRef(false)
  const noteQuery = useCallback((next: string | null) => {
    const was = typingRef.current
    typingRef.current = next !== null
    if (next === null) setThreadsOnly(false)
    if (next === null && !was) return
    setQuery(next)
    if (next === null) return setOpen(false)
    if (was) return
    setOpen(true)
    setSelected(0)
  }, [])
  const offerThreads = useCallback(() => {
    typingRef.current = false
    setThreadsOnly(true)
  }, [])
  const accept = useCallback((item: MentionPick) => {
    setOpen(!item.threadId && item.insertText.endsWith('/'))
    setSelected(0)
    return mentionOf(item)
  }, [])
  const close = useCallback(() => setOpen(false), [])
  const offer = { query: query ?? '', isOpen, threadsOnly }
  return { offer, selected, setSelected, noteQuery, offerThreads, accept, close }
}

export function useMention(wsId: string, chatId: string) {
  const { offer, selected, setSelected, ...acts } = useOffer()
  const items = useItems(wsId, chatId, offer)
  const shown = Math.min(selected, Math.max(0, items.length - 1))
  const move = useCallback(
    (direction: 1 | -1) =>
      setSelected((current) => (current + direction + items.length) % Math.max(1, items.length)),
    [items.length, setSelected],
  )
  return {
    ...acts,
    open: offer.isOpen,
    items,
    selected: shown,
    highlighted: offer.isOpen ? items[shown] : undefined,
    threadsOnly: offer.threadsOnly,
    query: splitQuery(offer.query).name,
    move,
  }
}
