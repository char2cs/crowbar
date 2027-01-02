import { forgetWithChat } from '@/features/agent/stores/chat-lifecycle'
import type { UnansweredSend } from '@/features/agent/stores/sending/unanswered/unanswered-send'
import { localKeys, readLocal, removeLocal, writeLocal } from '@/lib/persistence/local-storage'

const PREFIX = 'crowbar:send:v2:'

const chatPrefix = (chatId: string) => `${PREFIX}${encodeURIComponent(chatId)}:`
const keyOf = (chatId: string, requestId: string) =>
  `${chatPrefix(chatId)}${encodeURIComponent(requestId)}`

interface SendName {
  chatId: string
  requestId: string
}

interface Unsaved {
  send: UnansweredSend
  isOlderOnDisk: boolean
}

export function namedBy(key: string | null): SendName | null {
  if (!key?.startsWith(PREFIX)) return null
  const [chatId = '', requestId = ''] = key.slice(PREFIX.length).split(':').map(decodeURIComponent)
  return { chatId, requestId }
}

function createPlaces() {
  let last = 0
  return () => {
    const place = Math.max(Date.now(), last + 1)
    last = place
    return place
  }
}

const placeOf = ({ place = 0 }: UnansweredSend) => place

const nextPlace = createPlaces()

function createUnsaved() {
  const held = new Map<string, Unsaved>()
  const of = (key: string) => held.get(key)
  const keys = () => [...held.keys()]
  function keep(key: string, entry: Unsaved): void {
    held.set(key, entry)
  }
  function drop(key: string): void {
    held.delete(key)
  }
  return { of, keys, keep, drop }
}

const unsaved = createUnsaved()

export function saveSend(chatId: string, send: UnansweredSend): UnansweredSend {
  const key = keyOf(chatId, send.requestId)
  const kept = { ...send, place: send.place ?? nextPlace(), isUnsaved: undefined }
  if (writeLocal(key, JSON.stringify(kept))) {
    unsaved.drop(key)
    return kept
  }
  const held = { ...kept, isUnsaved: true as const }
  unsaved.keep(key, { send: held, isOlderOnDisk: readLocal(key) !== null })
  return held
}

function readSend(key: string): UnansweredSend | null {
  const here = unsaved.of(key)
  if (here && !here.isOlderOnDisk) return here.send
  const stored = readLocal(key)
  if (stored === null) return null
  return here?.send ?? (JSON.parse(stored) as UnansweredSend)
}

export const savedSend = (chatId: string, requestId: string) => readSend(keyOf(chatId, requestId))

export function claimSend(chatId: string, requestId: string): UnansweredSend | null {
  const key = keyOf(chatId, requestId)
  const held = readSend(key)
  removeLocal(key)
  unsaved.drop(key)
  return held
}

const keysOf = (prefix: string) => {
  const here = unsaved.keys().filter((key) => key.startsWith(prefix))
  return [...new Set([...localKeys(prefix), ...here])]
}

export const inOrder = (sends: UnansweredSend[]) =>
  [...sends].sort((a, b) => placeOf(a) - placeOf(b))

export function savedSends(chatId: string): UnansweredSend[] {
  const found = keysOf(chatPrefix(chatId)).map(readSend)
  return inOrder(found.filter((send) => send !== null))
}

export function forgetSendsBefore(at: number, isThere: (chatId: string) => boolean): void {
  const gone = keysOf(PREFIX).flatMap((key) => {
    const name = namedBy(key)
    return name && !isThere(name.chatId) ? [name] : []
  })
  for (const { chatId, requestId } of gone) {
    const send = savedSend(chatId, requestId)
    if (send && placeOf(send) < at) claimSend(chatId, requestId)
  }
}

function forgetSends(chatId: string): void {
  for (const { requestId } of savedSends(chatId)) claimSend(chatId, requestId)
}
forgetWithChat(forgetSends)
