import { getDB } from '@/lib/persistence/idb/idb'
import { vi } from 'vitest'
import { chatStore } from '@/features/agent/stores/chat-store'
import { forgetFeed, saveFeed } from '@/features/agent/stores/feed/feed-cache'
import { streamDaemon } from '@/__tests__/__fixtures__/daemon/stream-daemon'
import { applyReady } from '@/features/agent/stores/fold/fold-live'
import { emptyFeed } from '@/features/agent/stores/fold/feed-fold'
import { applyRows, ledger } from '@/__tests__/__fixtures__/transcript/ledger-rows'

export const SCOPE = 'chat:chat-1'
export const feed = (chatId = 'chat-1') => chatStore.getState().feeds[chatId]
export const push = (frame: object, scope = SCOPE) => streamDaemon.deliver({ scope, ...frame })
export const subs = (scope = SCOPE) =>
  streamDaemon.sent.filter((r) => r.op === 'sub' && r.scope === scope)

export const settled = async () => {
  await Promise.resolve()
  await forgetFeed('~', '~')
}

export async function toolArrives(l: ReturnType<typeof ledger>, n: number) {
  push({ t: 'row', row: l.tool('turn-1', `tool-${n}`, 'post') })
  vi.advanceTimersToNextFrame()
  await Promise.resolve()
}

export function rowsOf(n: number) {
  const l = ledger()
  return Array.from({ length: n }, (_, i) => l.prompt(`r${i + 1}`, `text ${i + 1}`))
}

export async function store(n: number, epoch = 'e1', chatId = 'chat-1') {
  saveFeed('local', chatId, applyReady(applyRows(emptyFeed(), rowsOf(n)), epoch))
  await settled()
}

export const shown = (n: number) => Array.from({ length: n }, (_, i) => `p:r${i + 1}`)

export async function holdCacheReads(): Promise<() => void> {
  let land!: () => void
  const blocked = new Promise<void>((resolve) => (land = resolve))
  const db = await getDB()
  const get = db.get.bind(db)
  vi.spyOn(db, 'get').mockImplementation(async (...args: Parameters<typeof get>) => {
    await blocked
    return get(...args)
  })
  return land
}
