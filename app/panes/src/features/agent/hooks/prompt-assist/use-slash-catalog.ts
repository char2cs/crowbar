import { getPlaceSlashCatalog } from '@/features/agent/api/chat/agent-chat-reads'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
import type { ComposerShape } from '@/features/agent/composer/plate/shape/composer-shape'
import type { usePlaceMention } from '@/features/agent/hooks/prompt-assist/use-place-mention'
import { useCallback, useEffect, useMemo, useRef, useState, type Dispatch } from 'react'
import { useChatPaneHost } from '@/features/hosts/lib/placement/host-resolve-cached'
import { getSlashCatalog } from '@/features/agent/api/chat/agent-chat-reads'
import type { SlashCatalog } from '@/features/agent/api/slash-catalog'
import type { SlashCatalogItem } from '@/features/agent/api/slash-catalog-item'
import { ApiError } from '@/lib/errors/problem/api-error'
import { useThreadLifecycle } from '@/features/agent/pane/frame/use-thread-lifecycle'
import type { SlashCatalogOptions } from '@/features/agent/hooks/prompt-assist/slash-catalog-options'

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

function useScoped<T>(scope: string, initial: T) {
  const [held, setHeld] = useState<Scoped<T>>({ scope, value: initial })
  if (held.scope !== scope) setHeld({ scope, value: initial })
  const set = useCallback((value: T) => setHeld({ scope, value }), [scope])
  return [held.scope === scope ? held.value : initial, set] as const
}

function useSlashMenu(scope: string) {
  const [open, setOpen] = useScoped(scope, false)
  const [chosen, setChosen] = useState(0)
  const [query, setQuery] = useState('')
  const leadingRef = useRef(false)
  const close = useCallback(() => setOpen(false), [setOpen])
  const openAtTop = useCallback(() => {
    setOpen(true)
    setChosen(0)
  }, [setOpen])
  const noteQuery = useCallback(
    (slashQuery: string | null) => {
      const leading = slashQuery !== null
      const was = leadingRef.current
      leadingRef.current = leading
      if (!leading && !was) return
      setQuery((slashQuery ?? '').trim().toLowerCase())
      if (leading && !was) return openAtTop()
      if (!leading) close()
    },
    [openAtTop, close],
  )
  const reset = useCallback(() => {
    leadingRef.current = false
    close()
  }, [close])
  const accept = useCallback(
    (item: Pick<SlashCatalogItem, 'insertText'>) => {
      leadingRef.current = item.insertText.startsWith('/')
      close()
      return item.insertText
    },
    [close],
  )
  return { open, chosen, setChosen, query, noteQuery, close, reset, accept }
}

function useCatalogProbe(input: ProbeInput, scope: string) {
  const { wsId, chatId, providerId, active, open } = input
  const [state, setState] = useScoped<SlashCatalogState>(scope, CLOSED)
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
  chosen: number,
  setChosen: Dispatch<number>,
) {
  const items = useMemo(
    () => [...rankCatalog(state, query)].sort((a, b) => commandGroup(a) - commandGroup(b)),
    [state, query],
  )

  const selected = Math.min(chosen, Math.max(0, items.length - 1))

  const move = useCallback(
    (direction: 1 | -1) => setChosen((selected + direction + items.length) % items.length),
    [selected, items.length, setChosen],
  )

  return { items, selected, move }
}

function useSlashList(scope: string) {
  const menu = useSlashMenu(scope)
  const [state, setState] = useScoped<SlashCatalogState>(scope, CLOSED)
  const show = useCallback(
    (catalog: SlashCatalog) => setState({ state: READY, catalog }),
    [setState],
  )
  const fail = useCallback((error: unknown) => setState(failure(error)), [setState])
  const listed = useSlashItems(state, menu.query, menu.chosen, menu.setChosen)
  const total = state.state === READY ? state.catalog.items.length : 0
  return { menu, state, show, fail, total, ...listed }
}

export function useSlashCatalog(options: SlashCatalogOptions) {
  const scope = scopeOf(options)
  const menu = useSlashMenu(scope)
  const hostId = useChatPaneHost(options.wsId, options.chatId)
  const unready = useThreadLifecycle(hostId ?? '', options.chatId)
  const active = options.active && !unready
  const state = useCatalogProbe({ ...options, active, open: menu.open }, scope)

  const { items, selected, move } = useSlashItems(state, menu.query, menu.chosen, menu.setChosen)
  const total = state.state === READY ? state.catalog.items.length : 0
  const highlighted = menu.open ? items[selected] : undefined

  return {
    state,
    open: menu.open,
    items,
    total,
    query: menu.query,
    selected,
    highlighted,
    noteQuery: menu.noteQuery,
    close: menu.close,
    reset: menu.reset,
    move,
    accept: menu.accept,
  }
}

const PLACE_GAPS: Record<NonNullable<PlaceCommandsInput['gap']>, string> = {
  noPlace: 'Choose a place to list its commands.',
  away: 'Your computer can’t be reached. Commands are listed once it answers.',
  noThread: 'Commands are listed once this folder has a thread.',
}
const UNREAD = 'Commands couldn’t be listed.'
const LATER = 'Commands are listed once the thread has started.'
const MORE_LATER = 'More commands are listed once the thread has started.'
const NONE = 'This agent has no commands to list.'

type List = ReturnType<typeof useSlashList>

function noteOf({ state, total }: List): string | undefined {
  if (state.state === 'error') return UNREAD
  if (state.state !== 'ready') return undefined
  if (state.catalog.completeness !== 'declared') return total === 0 ? NONE : undefined
  return total === 0 ? LATER : MORE_LATER
}

interface PlaceCommandsInput {
  placeId: string
  providerId: string
  gap: ReturnType<typeof usePlaceMention>['gap']
  editor: () => ChatMarkdownEditorHandle | null
}

export function usePlaceCommands({ placeId, providerId, gap, editor }: PlaceCommandsInput) {
  const list = useSlashList(JSON.stringify([placeId, providerId]))
  const { menu, items, selected, move, fail, show } = list
  const isWanted = menu.open && !gap && providerId !== ''

  useEffect(() => {
    if (!isWanted) return
    const controller = new AbortController()
    const { signal } = controller
    getPlaceSlashCatalog(placeId, providerId, signal).then(
      (catalog) => !signal.aborted && show(catalog),
      (error: unknown) => !signal.aborted && fail(error),
    )
    return () => controller.abort()
  }, [isWanted, placeId, providerId, show, fail])

  const picker = {
    open: menu.open,
    items: gap ? [] : items,
    highlighted: menu.open && !gap ? items[selected] : undefined,
    close: menu.close,
    move,
  }

  return {
    picker,
    selected,
    query: menu.query,
    total: list.total,
    note: gap ? PLACE_GAPS[gap] : noteOf(list),
    noteShape: (shape: ComposerShape) => menu.noteQuery(shape.slashQuery),
    pick: (item: Pick<SlashCatalogItem, 'insertText'>) =>
      editor()?.completeCommand(menu.accept(item)),
    offer: () => editor()?.startCommand(),
  }
}
