import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type Dispatch,
  type MutableRefObject,
} from 'react'
import { getSlashCatalog } from '@/features/agent/api/agent-chat-reads'
import type { SlashCatalog } from '@/features/agent/api/slash-catalog'
import type { SlashCatalogItem } from '@/features/agent/api/slash-catalog-item'
import { ApiError } from '@/lib/errors/api-error'
import type { SlashCatalogOptions } from '@/features/agent/hooks/slash-catalog-options'

const SLASH_DEBOUNCE_MS = 150
const UNPROCESSABLE_STATUS = 422
const READY = 'ready'
const ERROR = 'error'

export function commandGroup(item: Partial<Pick<SlashCatalogItem, 'kind' | 'terminal'>>): number {
  if (item.kind === 'skill') return 2
  return item.terminal ? 1 : 0
}

type SlashCatalogState =
  | { state: 'closed' }
  | { state: 'ready'; catalog: SlashCatalog }
  | { state: 'error'; error: Error; unavailable: boolean }

type ProbeInput = SlashCatalogOptions & { open: boolean }

interface Probe {
  signal: AbortSignal
  providerAtRequest: string
  providerRef: { current: string }
  setState: Dispatch<SlashCatalogState>
}

interface Scoped<T> {
  scope: string
  value: T
}

const CLOSED: SlashCatalogState = { state: 'closed' }

function isAbort(error: unknown): boolean {
  return error instanceof DOMException && error.name === 'AbortError'
}

function failure(error: unknown): SlashCatalogState {
  return {
    state: ERROR,
    error: error instanceof Error ? error : new Error(String(error)),
    unavailable: error instanceof ApiError && error.status === UNPROCESSABLE_STATUS,
  }
}

function answersCurrentProvider(catalog: SlashCatalog, probe: Probe): boolean {
  const current = probe.providerAtRequest === probe.providerRef.current
  return !probe.signal.aborted && current && catalog.providerId === probe.providerAtRequest
}

function probeCatalog(wsId: string, chatId: string, probe: Probe) {
  return getSlashCatalog(wsId, chatId, probe.signal)
    .then((catalog) => {
      if (answersCurrentProvider(catalog, probe)) probe.setState({ state: READY, catalog })
    })
    .catch((error: unknown) => {
      if (probe.signal.aborted || isAbort(error)) return
      probe.setState(failure(error))
    })
}

function startDebouncedProbe(probe: (signal: AbortSignal) => unknown): () => void {
  const controller = new AbortController()
  const timer = window.setTimeout(() => void probe(controller.signal), SLASH_DEBOUNCE_MS)
  return () => {
    window.clearTimeout(timer)
    controller.abort()
  }
}

function rankCatalog(state: SlashCatalogState, query: string): SlashCatalogItem[] {
  if (state.state !== READY) return []
  if (!query) return state.catalog.items
  const named = (item: SlashCatalogItem) =>
    item.insertText.replace(/^[/$]/, '').toLowerCase().startsWith(query)
  const mentions = (item: SlashCatalogItem) =>
    `${item.label}\n${item.description}\n${item.source}\n${item.insertText}`
      .toLowerCase()
      .includes(query)
  const all = state.catalog.items
  return [...all.filter(named), ...all.filter((item) => !named(item) && mentions(item))]
}

function scopeOf({ wsId, chatId, providerId }: SlashCatalogOptions): string {
  return JSON.stringify([wsId, chatId, providerId])
}

function useScopedOpen(scope: string) {
  const [openScope, setOpenScope] = useState<string | null>(null)
  const setOpen = useCallback((next: boolean) => setOpenScope(next ? scope : null), [scope])
  return [openScope === scope, setOpen] as const
}

function useQueryNotes(
  leadingRef: MutableRefObject<boolean>,
  setQuery: (query: string) => void,
  setOpen: (open: boolean) => void,
  openAtTop: () => void,
) {
  return useCallback(
    (slashQuery: string | null) => {
      const leading = slashQuery !== null
      const was = leadingRef.current
      leadingRef.current = leading
      if (!leading && !was) return
      setQuery((slashQuery ?? '').trim().toLowerCase())
      if (leading && !was) return openAtTop()
      if (!leading) setOpen(false)
    },
    [leadingRef, setQuery, setOpen, openAtTop],
  )
}

function useSlashMenu(scope: string) {
  const [open, setOpen] = useScopedOpen(scope)
  const [selected, setSelected] = useState(0)
  const [query, setQuery] = useState('')
  const leadingRef = useRef(false)

  const openAtTop = useCallback(() => {
    setOpen(true)
    setSelected(0)
  }, [setOpen])

  const noteQuery = useQueryNotes(leadingRef, setQuery, setOpen, openAtTop)
  const close = useCallback(() => setOpen(false), [setOpen])

  const reset = useCallback(() => {
    leadingRef.current = false
    setOpen(false)
  }, [setOpen])

  const accept = useCallback(
    (item: Pick<SlashCatalogItem, 'insertText'>) => {
      leadingRef.current = item.insertText.startsWith('/')
      setOpen(false)
      return item.insertText
    },
    [setOpen],
  )

  return { open, selected, setSelected, query, noteQuery, close, reset, accept }
}

function useCatalogProbe(input: ProbeInput, scope: string) {
  const { wsId, chatId, providerId, active, open } = input
  const [held, setHeld] = useState<Scoped<SlashCatalogState>>({ scope, value: CLOSED })
  if (held.scope !== scope) setHeld({ scope, value: CLOSED })
  const state = held.scope === scope ? held.value : CLOSED
  const setState = useCallback((value: SlashCatalogState) => setHeld({ scope, value }), [scope])
  const providerRef = useRef(providerId)
  providerRef.current = providerId

  const probe = useCallback(
    (signal: AbortSignal) =>
      probeCatalog(wsId, chatId, { signal, providerAtRequest: providerId, providerRef, setState }),
    [wsId, chatId, providerId, setState],
  )

  const cached = state.state === READY || (state.state === ERROR && state.unavailable)
  useEffect(() => {
    if (!active || cached) return
    const controller = new AbortController()
    void probe(controller.signal)
    return () => controller.abort()
  }, [active, cached, probe])

  useEffect(() => {
    if (!open || !active) return
    return startDebouncedProbe(probe)
  }, [open, active, probe])

  return state
}

function useSlashItems(
  state: SlashCatalogState,
  query: string,
  selected: number,
  setSelected: Dispatch<number | ((current: number) => number)>,
) {
  const items = useMemo(
    () => [...rankCatalog(state, query)].sort((a, b) => commandGroup(a) - commandGroup(b)),
    [state, query],
  )

  useEffect(() => {
    if (selected >= items.length) setSelected(Math.max(0, items.length - 1))
  }, [items.length, selected, setSelected])

  const move = useCallback(
    (direction: 1 | -1) =>
      setSelected((current) => (current + direction + items.length) % items.length),
    [items.length, setSelected],
  )

  return { items, move }
}

export function useSlashCatalog(options: SlashCatalogOptions) {
  const scope = scopeOf(options)
  const menu = useSlashMenu(scope)
  const state = useCatalogProbe({ ...options, open: menu.open }, scope)

  const { items, move } = useSlashItems(state, menu.query, menu.selected, menu.setSelected)
  const total = state.state === READY ? state.catalog.items.length : 0
  const highlighted = menu.open ? items[menu.selected] : undefined

  return {
    state,
    open: menu.open,
    items,
    total,
    query: menu.query,
    selected: menu.selected,
    highlighted,
    noteQuery: menu.noteQuery,
    close: menu.close,
    reset: menu.reset,
    move,
    accept: menu.accept,
  }
}
