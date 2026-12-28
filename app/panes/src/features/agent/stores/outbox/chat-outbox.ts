import { ApiError, isNotFoundError } from '@/lib/errors/problem/api-error'
import type { ProblemCode } from '@/lib/errors/problem/problem-code'
import { report } from '@/lib/errors/report'
import { actionErrorMessage } from '@/features/hosts/lib/host-failure-notice'
import { toastManager } from '@/lib/interaction/toast-manager'
import {
  retractPrompt,
  stopChat,
  submitAgentPrompt,
} from '@/features/agent/api/chat/agent-chat-commands'
import { attachFeed } from '@/features/agent/stores/feed/chat-feed'
import { chatHostOf } from '@/lib/host/host-resolve'
import { feedHostOf } from '@/features/hosts/lib/placement/host-resolve-cached'
import { promptStashRegistry } from '@/features/agent/stores/prompt/prompt-stash-registry'
import {
  addPromptStash,
  createPromptStash,
  loadPromptStashes,
  savePromptStashes,
} from '@/features/agent/composer/draft/stash/prompt-stash-persistence'
import { chatStore } from '@/features/agent/stores/chat-store'
import type { ChatStoreState } from '@/features/agent/stores/chat-store-state'
import type { SubmitAgentPromptOptions } from '@/features/agent/api/prompt/submit-agent-prompt-options'
import { clearStopping, markStopping } from '@/features/agent/stores/feed/feed-folds'
import { entityOf, entityStore, patchEntities } from '@/core/entities/entity/entity-store'
import type { EntityState } from '@/core/entities/entity/entity-state'
import { entityKey } from '@/core/stream/scope/host-scope'
import {
  providersOf,
  useAgentProvidersStore,
} from '@/features/settings/stores/agent-providers-store'
import { forgetWithChat } from '@/features/agent/stores/chat-lifecycle'
import {
  mayBeHeld,
  momentsOf,
  newestRetractable,
  nextToSend,
  onCarriedShown,
  onRowsApplied,
  onSendFailed,
  onSending,
  onSent,
  promptSpoke,
  refusal,
  retryFailed,
  retryRow,
} from '@/features/agent/stores/outbox/outbox'
import { mintRequestId } from '@/features/agent/stores/outbox/mint-request-id'
import type { OutboxItem } from '@/features/agent/stores/item/work/outbox-item'
import type { SendFailure } from '@/features/agent/stores/outbox/send-failure'
import type { PromptInput } from '@/features/agent/stores/prompt/prompt-input'
import type { SendResult } from '@/features/agent/stores/outbox/send-result'

const QUEUED = 'queued'
const SENDING = 'sending'
const FAILED = 'failed'
const CONFLICT_STATUS = 409
const NO_ITEMS: OutboxItem[] = []
const SHOWN_WITHOUT_A_TOAST: readonly ProblemCode[] = [
  'chat_busy',
  'session_lost',
  'agent_not_started',
  'failed_dependency',
]
interface Pending {
  promise: Promise<string | null>
  resolve: (text: string | null) => void
}

function createFeedHolds() {
  const feeds = new Map<string, () => void>()
  const has = (chatId: string) => feeds.has(chatId)
  function keep(chatId: string, release: () => void): void {
    feeds.set(chatId, release)
  }
  function release(chatId: string): void {
    feeds.get(chatId)?.()
    feeds.delete(chatId)
  }
  return { has, keep, release }
}

function createTakeBacks() {
  const takeBacks = new Map<string, Pending>()
  const of = (requestId: string) => takeBacks.get(requestId)
  function add(requestId: string, pending: Pending): void {
    takeBacks.set(requestId, pending)
  }
  function claim(requestId: string): Pending | undefined {
    const pending = takeBacks.get(requestId)
    takeBacks.delete(requestId)
    return pending
  }
  return { of, add, claim }
}

function createTerminalHolds() {
  const terminals = new Map<string, number>()
  const has = (chatId: string) => terminals.has(chatId)
  function hold(chatId: string): void {
    terminals.set(chatId, (terminals.get(chatId) ?? 0) + 1)
  }
  function release(chatId: string): void {
    const left = (terminals.get(chatId) ?? 1) - 1
    if (left > 0) terminals.set(chatId, left)
    if (left <= 0) terminals.delete(chatId)
  }
  return { has, hold, release }
}

const feedHolds = createFeedHolds()
const takeBacks = createTakeBacks()
const terminalHolds = createTerminalHolds()

function itemsOf(chatId: string): OutboxItem[] {
  return chatStore.getState().outbox[chatId] ?? NO_ITEMS
}

const stashIdOf = (item: OutboxItem) => `unsent:${item.requestId}`

function unsentById(items: OutboxItem[]) {
  const unsent = items.filter((item) => item.state === FAILED || item.state === QUEUED)
  return new Map(unsent.map((item) => [stashIdOf(item), item]))
}

function stashUnsent(chatId: string, before: OutboxItem[], next: OutboxItem[]) {
  const was = unsentById(before)
  const now = unsentById(next)
  const left = new Set([...was.keys()].filter((id) => !now.has(id)))
  const added = [...now].filter(([id]) => !was.has(id))
  const wsId = (added[0]?.[1] ?? was.get([...left][0] ?? ''))?.wsId
  if (!wsId) return
  const kept = loadPromptStashes(wsId, chatId).filter((stash) => !left.has(stash.id))
  const stashes = added.reduce((items, [id, item]) => {
    const stash = createPromptStash(item.text, { id })
    return stash ? addPromptStash(items, stash) : items
  }, kept)
  savePromptStashes(promptStashRegistry, wsId, chatId, stashes)
}

function update(chatId: string, change: (items: OutboxItem[]) => OutboxItem[]) {
  const before = itemsOf(chatId)
  const next = change(before)
  if (next === before) return
  stashUnsent(chatId, before, next)
  const { [chatId]: _old, ...rest } = chatStore.getState().outbox
  chatStore.setState({ outbox: next.length > 0 ? { ...rest, [chatId]: next } : rest })
  const hostId = next.length > 0 && !feedHolds.has(chatId) ? feedHostOf(chatId) : null
  if (hostId) feedHolds.keep(chatId, attachFeed(hostId, chatId))
  if (next.length === 0) feedHolds.release(chatId)
}

const drop = (chatId: string, requestId: string) =>
  update(chatId, (items) => items.filter((item) => item.requestId !== requestId))

function failureOf(error: unknown): SendFailure {
  const message = actionErrorMessage(error, String(error))
  if (error instanceof ApiError) return { status: error.status, code: error.problem.code, message }
  return { message }
}

function drain(chatId: string) {
  const feed = chatStore.getState().feeds[chatId]
  if (feed?.status !== 'live' || terminalHolds.has(chatId)) return
  const hostId = chatHostOf(chatId)
  const chat = hostId ? entityOf(entityStore.getState(), 'chat', hostId, chatId) : undefined
  if (chat?.terminalWait !== undefined) return
  const providers = providersOf(useAgentProvidersStore.getState(), hostId)
  const head = nextToSend(itemsOf(chatId), feed, momentsOf(providers, chat?.activeProviderId))
  if (head) void send(chatId, head)
}

function rememberPick(chatId: string, item: OutboxItem) {
  const hostId = chatHostOf(chatId)
  const picked = item.model !== undefined || item.effort !== undefined
  if (!hostId || !picked) return
  const pick = { model: item.model ?? '', effort: item.effort ?? '' }
  patchEntities('chat', { [entityKey(hostId, chatId)]: pick })
}

function promptOptions(chatId: string, item: OutboxItem): SubmitAgentPromptOptions {
  return {
    wsId: item.wsId,
    id: chatId,
    text: item.text,
    clientRequestId: item.requestId,
    provider: item.provider ?? '',
    model: item.model,
    effort: item.effort,
    retryOf: item.retryOf,
  }
}

async function send(chatId: string, item: OutboxItem) {
  update(chatId, (items) => onSending(items, item.requestId))
  const feedAtSend = chatStore.getState().feeds[chatId]
  let failure: unknown
  try {
    await submitAgentPrompt(promptOptions(chatId, item))
    rememberPick(chatId, item)
    update(chatId, (items) => onSent(items, item.requestId))
    drain(chatId)
  } catch (error) {
    failure = error
    update(chatId, (items) => onSendFailed(items, item.requestId, failureOf(error)))
    const movedOn = chatStore.getState().feeds[chatId]?.facts !== feedAtSend?.facts
    if (failureOf(error).code !== 'chat_busy' || movedOn) drain(chatId)
  }
  const waiting = takeBacks.claim(item.requestId)
  if (waiting) {
    waiting.resolve(await answerEsc(chatId, item, failure))
    return
  }
  const { code } = failureOf(failure)
  const stillHere = itemsOf(chatId).some((left) => left.requestId === item.requestId)
  const expected = code !== undefined && SHOWN_WITHOUT_A_TOAST.includes(code)
  const surfaced = stillHere && !expected
  if (failure && surfaced) report(failure, { action: 'Couldn’t send the prompt' })
}

function answerEsc(chatId: string, item: OutboxItem, failure: unknown) {
  if (failure !== undefined && !mayBeHeld(failureOf(failure))) {
    drop(chatId, item.requestId)
    return Promise.resolve(item.text)
  }
  return takeBack(item.wsId, chatId, item.requestId, item.text)
}

async function takeBack(
  wsId: string,
  chatId: string,
  requestId: string,
  unsentText?: string,
): Promise<string | null> {
  try {
    const answer = await retractPrompt(wsId, chatId, requestId)
    drop(chatId, requestId)
    const spoke = promptSpoke(chatStore.getState().feeds[chatId], requestId)
    return answer.state === 'interrupted' && spoke ? null : answer.text
  } catch (error) {
    return takeBackFailed(chatId, requestId, error, unsentText)
  }
}

function takeBackFailed(
  chatId: string,
  requestId: string,
  error: unknown,
  unsentText?: string,
): string | null {
  if (isNotFoundError(error)) {
    drop(chatId, requestId)
    return unsentText ?? null
  }
  if (error instanceof ApiError && error.problem.code === 'prompt_with_provider') {
    toastManager.add({ type: 'error', title: WITH_PROVIDER, description: 'Stop ends its turn.' })
    return null
  }
  const conflict = error instanceof ApiError && error.status === CONFLICT_STATUS
  if (!conflict) report(error, { action: 'Couldn’t take the prompt back' })
  return null
}

const WITH_PROVIDER = 'Its provider already has this prompt'
function retracting(requestId: string, answer: Promise<string | null>) {
  const id = `retracting:${requestId}`
  toastManager.add({ id, type: 'loading', title: 'Taking the prompt back…', timeout: 0 })
  return answer.finally(() => toastManager.close(id))
}

function redrainOnFeedChange(state: ChatStoreState, prev: ChatStoreState) {
  for (const chatId of Object.keys(state.outbox)) {
    const feed = state.feeds[chatId]
    const was = prev.feeds[chatId]
    const unchanged = feed?.facts === was?.facts && feed?.status === was?.status
    if (unchanged && feed?.order === was?.order) continue
    if (feed) update(chatId, (items) => onCarriedShown(onRowsApplied(items, feed.facts), feed))
    drain(chatId)
  }
}

function redrainOnChatChange(s: EntityState, prev: EntityState) {
  if (s.byKind.chat === prev.byKind.chat) return
  for (const chatId of Object.keys(chatStore.getState().outbox)) {
    const hostId = chatHostOf(chatId)
    const key = hostId && entityKey(hostId, chatId)
    if (key && s.byKind.chat[key] !== prev.byKind.chat[key]) drain(chatId)
  }
}

function redrainOnProvidersChange() {
  for (const chatId of Object.keys(chatStore.getState().outbox)) drain(chatId)
}

function once(run: () => void): () => void {
  let done = false
  return () => {
    if (done) return
    done = true
    run()
  }
}

const watch = once(() => {
  chatStore.subscribe(redrainOnFeedChange)
  entityStore.subscribe(redrainOnChatChange)
  useAgentProvidersStore.subscribe(redrainOnProvidersChange)
})

export function sendPrompt(wsId: string, chatId: string, input: PromptInput): SendResult {
  const text = input.text.trim()
  const refused = refusal(text)
  if (refused !== null) return refused ? { ok: false, error: refused } : { ok: false }
  watch()
  const item: OutboxItem = {
    ...input,
    text,
    wsId,
    requestId: mintRequestId(),
    state: QUEUED,
    enteredAt: new Date().toISOString(),
  }
  update(chatId, (items) => [...items, item])
  drain(chatId)
  return { ok: true }
}

export function recordCarriedPrompt(chatId: string, text: string): void {
  watch()
  const item: OutboxItem = {
    requestId: mintRequestId(),
    wsId: chatId,
    text,
    state: SENDING,
    carried: true,
  }
  update(chatId, (items) => [...items, item])
}

export function dropCarriedPrompt(chatId: string): void {
  update(chatId, (items) => items.filter((item) => !item.carried))
}

export function retractNewest(wsId: string, chatId: string): Promise<string | null> | null {
  const feed = chatStore.getState().feeds[chatId]
  if (!feed) return null
  const target = newestRetractable(itemsOf(chatId), feed)
  switch (target?.kind) {
    case 'unsent':
      drop(chatId, target.item.requestId)
      return Promise.resolve(target.item.text)
    case 'in_flight': {
      const { requestId } = target.item
      const already = takeBacks.of(requestId)
      if (already) return already.promise
      update(chatId, (items) =>
        items.map((item) =>
          item.requestId === requestId ? { ...item, retractOnAck: true } : item,
        ),
      )
      let resolve: (text: string | null) => void = () => {}
      const promise = new Promise<string | null>((settle) => (resolve = settle))
      takeBacks.add(requestId, { promise, resolve })
      return retracting(requestId, promise)
    }
    case 'held':
      return retracting(target.requestId, takeBack(wsId, chatId, target.requestId, target.text))
    case 'stop':
      return stopTurn(wsId, chatId).then(() => null)
    default:
      return null
  }
}

export function stopTurn(wsId: string, chatId: string): Promise<void> {
  markStopping(chatId)
  return stopChat(wsId, chatId).then(
    () => undefined,
    (error: unknown) => {
      clearStopping(chatId)
      report(error, { action: 'Couldn’t stop the turn' })
    },
  )
}

function freshItem(wsId: string, requestId: string, text: string): OutboxItem {
  return { requestId, wsId, text, state: QUEUED }
}

export function retryPrompt(wsId: string, chatId: string, requestId: string) {
  const freshId = mintRequestId()
  const feed = chatStore.getState().feeds[chatId]
  const found = feed?.items.get(`p:${requestId}`)
  const row = found?.kind === 'user' ? found : undefined
  watch()
  const retryFromRow = (items: OutboxItem[]) => {
    if (!feed || !row) return items
    return retryRow(items, feed.facts, row, freshItem(wsId, freshId, row.text))
  }
  update(chatId, (items) => {
    const retried = retryFailed(items, requestId, freshId)
    return retried === items ? retryFromRow(items) : retried
  })
  drain(chatId)
}

export function discardPrompt(chatId: string, requestId: string) {
  update(chatId, (items) =>
    items.filter((item) => item.requestId !== requestId || item.state === SENDING),
  )
  drain(chatId)
}

export function takeUnsent(chatId: string, stashId: string): string | null | undefined {
  const item = itemsOf(chatId).find((candidate) => stashIdOf(candidate) === stashId)
  if (!item) return undefined
  if (item.state === SENDING) return null
  discardPrompt(chatId, item.requestId)
  return item.text
}

export function discardUnsent(chatId: string) {
  update(chatId, (items) => items.filter((item) => item.state === SENDING))
}

export function holdForTerminal(chatId: string): () => void {
  terminalHolds.hold(chatId)
  let held = true
  return () => {
    if (!held) return
    held = false
    terminalHolds.release(chatId)
    drain(chatId)
  }
}

function forgetOutbox(chatId: string) {
  update(chatId, () => NO_ITEMS)
}
forgetWithChat(forgetOutbox)
