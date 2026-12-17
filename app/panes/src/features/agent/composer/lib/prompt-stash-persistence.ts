import type { PromptStash } from '@/features/agent/composer/lib/prompt-stash'
import { IS_MAC } from '@/utils/platform'
import { nanoid } from 'nanoid'
import { readLocal, removeLocal, writeLocal } from '@/lib/local-storage'

interface StoredPromptStashesV1 {
  version: 1
  items: PromptStash[]
}

const MAX_PROMPT_STASHES = 20
const MAX_PROMPT_STASH_BYTES = 64 * 1024
const MAX_PROMPT_STASH_VALUE_BYTES = 512 * 1024
const MAX_PROMPT_STASHES_TOTAL_BYTES = 2 * 1024 * 1024
const MAX_STASH_ID_LENGTH = 128
const KEY_PREFIX = 'crowbar:agent-prompt-stashes:v1:'

function promptStashStorageKey(wsId: string, chatId: string): string {
  return `${KEY_PREFIX}${encodeURIComponent(wsId)}:${encodeURIComponent(chatId)}`
}

function byteLength(value: string): number {
  return new TextEncoder().encode(value).byteLength
}

function storageBytes(value: string): number {
  return value.length * 2
}

const isText = (value: unknown): value is string => typeof value === 'string'

function hasValidId(item: Partial<PromptStash>): boolean {
  return isText(item.id) && item.id.length > 0 && item.id.length <= MAX_STASH_ID_LENGTH
}

function hasValidMarkdown(item: Partial<PromptStash>): boolean {
  return (
    isText(item.markdown) &&
    item.markdown.trim().length > 0 &&
    byteLength(item.markdown) <= MAX_PROMPT_STASH_BYTES
  )
}

function hasValidDate(item: Partial<PromptStash>): boolean {
  return isText(item.createdAt) && Number.isFinite(Date.parse(item.createdAt))
}

function isPromptStash(value: unknown): value is PromptStash {
  if (!value || typeof value !== 'object') return false
  const item = value as Partial<PromptStash>
  return hasValidId(item) && hasValidMarkdown(item) && hasValidDate(item)
}

function serialized(items: PromptStash[]): string {
  return JSON.stringify({ version: 1, items } satisfies StoredPromptStashesV1)
}

function isValidCollection(items: PromptStash[]): boolean {
  return items.length <= MAX_PROMPT_STASHES && items.every(isPromptStash)
}

function stashEntry(stored: string | null, except: string): [string, string][] {
  if (!stored?.startsWith(KEY_PREFIX) || stored === except) return []
  const stash = localStorage.getItem(stored)
  return stash === null ? [] : [[stored, stash]]
}

function otherStashes(key: string): [string, string][] {
  try {
    const keys = Array.from({ length: localStorage.length }, (_, index) => localStorage.key(index))
    return keys.flatMap((stored) => stashEntry(stored, key))
  } catch {
    return []
  }
}

function fitsStorageBudget(key: string, value: string): boolean {
  const own = storageBytes(key) + storageBytes(value)
  if (own > MAX_PROMPT_STASH_VALUE_BYTES) return false
  const others = otherStashes(key).reduce(
    (total, [storedKey, storedValue]) =>
      total + storageBytes(storedKey) + storageBytes(storedValue),
    0,
  )
  return own + others <= MAX_PROMPT_STASHES_TOTAL_BYTES
}

function blobNotice(imageMarker: string, label: string): string {
  const kind = imageMarker ? 'Image' : 'File'
  return `> ${kind} “${label || 'unnamed'}” was still uploading when this draft was stashed. Attach it again before sending.`
}

function invalidRefNotice(label: string): string {
  return `> Attachment “${label || 'unnamed'}” had an invalid Crowbar reference when this draft was stashed. Attach it again before sending.`
}

function stashedLink(whole: string, imageMarker: string, label: string, ref: string): string {
  const normalizedRef = ref.trim().replace(/^<|>$/g, '')
  if (normalizedRef.startsWith('blob:')) return blobNotice(imageMarker, label)
  const crowbarRef = normalizedRef.startsWith('chats/')
  if (crowbarRef && !/^chats\/[^/]+\/attachments\/.+/.test(normalizedRef)) {
    return invalidRefNotice(label)
  }
  return whole
}

function makePromptStashMarkdown(markdown: string): string {
  return markdown.replace(/(!?)\[([^\]]*)\]\(([^)]+)\)/g, stashedLink)
}

export function createPromptStash(
  markdown: string,
  options: { id?: string; now?: Date } = {},
): PromptStash | null {
  const prepared = makePromptStashMarkdown(markdown).trim()
  if (!prepared || byteLength(prepared) > MAX_PROMPT_STASH_BYTES) return null
  const id = options.id ?? nanoid()
  const item = {
    id,
    markdown: prepared,
    createdAt: (options.now ?? new Date()).toISOString(),
  }
  return isPromptStash(item) ? item : null
}

export function addPromptStash(items: PromptStash[], item: PromptStash): PromptStash[] {
  return [item, ...items.filter((candidate) => candidate.id !== item.id)].slice(
    0,
    MAX_PROMPT_STASHES,
  )
}

export function loadPromptStashes(wsId: string, chatId: string): PromptStash[] {
  const key = promptStashStorageKey(wsId, chatId)
  const raw = readLocal(key)
  if (!raw) return []
  const items =
    storageBytes(key) + storageBytes(raw) > MAX_PROMPT_STASH_VALUE_BYTES ? null : parsedItems(raw)
  if (items) return items
  removeLocal(key)
  return []
}

function parsedItems(raw: string): PromptStash[] | null {
  try {
    const parsed = JSON.parse(raw) as Partial<StoredPromptStashesV1>
    if (parsed.version !== 1 || !Array.isArray(parsed.items)) return null
    return isValidCollection(parsed.items) ? parsed.items : null
  } catch {
    return null
  }
}

interface Snapshot {
  raw: string | null
  items: PromptStash[]
}

export class StashRegistry {
  private readonly listeners = new Set<() => void>()
  private readonly snapshots = new Map<string, Snapshot>()

  subscribe(listener: () => void): () => void {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  notify(): void {
    for (const listener of this.listeners) listener()
  }

  snapshot(key: string, raw: string | null, load: () => PromptStash[]): PromptStash[] {
    const cached = this.snapshots.get(key)
    if (cached?.raw === raw) return cached.items
    const items = load()
    this.snapshots.set(key, { raw, items })
    return items
  }
}

export function subscribePromptStashes(registry: StashRegistry, listener: () => void): () => void {
  return registry.subscribe(listener)
}

export function promptStashesSnapshot(
  registry: StashRegistry,
  wsId: string,
  chatId: string,
): PromptStash[] {
  const key = promptStashStorageKey(wsId, chatId)
  return registry.snapshot(key, readLocal(key), () => loadPromptStashes(wsId, chatId))
}

function persistStashes(key: string, items: PromptStash[]): boolean {
  if (items.length === 0) {
    removeLocal(key)
    return true
  }
  const value = serialized(items)
  return fitsStorageBudget(key, value) && writeLocal(key, value)
}

export function savePromptStashes(
  registry: StashRegistry,
  wsId: string,
  chatId: string,
  items: PromptStash[],
): boolean {
  if (!isValidCollection(items)) return false
  if (!persistStashes(promptStashStorageKey(wsId, chatId), items)) return false
  registry.notify()
  return true
}

export function stashPrompt(
  registry: StashRegistry,
  wsId: string,
  chatId: string,
  markdown: string,
): boolean {
  const item = createPromptStash(markdown)
  if (!item) return false
  return savePromptStashes(
    registry,
    wsId,
    chatId,
    addPromptStash(loadPromptStashes(wsId, chatId), item),
  )
}

interface StashShortcutEvent {
  key: string
  metaKey: boolean
  ctrlKey: boolean
  shiftKey: boolean
  altKey: boolean
  repeat: boolean
}

export function matchesPromptStashShortcut(event: StashShortcutEvent, macOS = IS_MAC): boolean {
  const modifier = macOS ? event.metaKey && !event.ctrlKey : event.ctrlKey && !event.metaKey
  return (
    modifier && !event.shiftKey && !event.altKey && !event.repeat && event.key.toLowerCase() === 's'
  )
}
