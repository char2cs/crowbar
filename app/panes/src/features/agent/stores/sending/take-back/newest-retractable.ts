import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import type { UserItem } from '@/features/agent/stores/item/dialogue/user-item'
import type { SendingItem } from '@/features/agent/stores/item/work/sending-item'
import type { Retractable } from '@/features/agent/stores/sending/take-back/retractable'

const PENDING = 'pending'
const DELIVERED = 'delivered'

const spoke = (feed: ChatFeed, turnId: string) =>
  feed.facts.output[turnId] === true ||
  feed.liveTail.some((id) => feed.items.get(id)?.turnId === turnId)

export function promptSpoke(feed: ChatFeed | undefined, requestId: string) {
  const fact = feed?.facts.prompts[requestId]
  const turnId =
    fact?.state === 'delivered' || fact?.state === 'retracted' ? fact.turnId : undefined
  return feed !== undefined && turnId !== undefined && spoke(feed, turnId)
}

const heldPrompt = (requestId: string, text: string): Retractable => ({
  kind: 'held',
  requestId,
  text,
})

const stopIfRunning = (feed: ChatFeed): Retractable | null =>
  feed.facts.running ? { kind: 'stop' } : null

const isCrowbarPrompt = (item: TranscriptItem | undefined): item is UserItem =>
  item?.kind === 'user' && item.origin === 'crowbar'

function lastCrowbarPrompt(feed: ChatFeed): UserItem | undefined {
  return feed.order.reduceRight<UserItem | undefined>((found, id) => {
    const candidate = feed.items.get(id)
    return found ?? (isCrowbarPrompt(candidate) ? candidate : undefined)
  }, undefined)
}

function retractablePrompt(feed: ChatFeed, item: UserItem | undefined): Retractable | null {
  const requestId = item?.requestId
  if (!item || !requestId) return stopIfRunning(feed)
  const fact = feed.facts.prompts[requestId]
  if (fact?.state === PENDING) return heldPrompt(requestId, item.text)
  if (fact?.state !== DELIVERED) return stopIfRunning(feed)
  if (fact.turnId !== feed.facts.running?.turnId) return stopIfRunning(feed)
  return spoke(feed, fact.turnId) ? { kind: 'stop' } : heldPrompt(requestId, item.text)
}

export function newestRetractable(items: SendingItem[], feed: ChatFeed): Retractable | null {
  const newest = items.at(-1)
  if (newest?.carried) return stopIfRunning(feed)
  if (newest?.acked) return heldPrompt(newest.requestId, newest.text)
  if (newest) return { kind: 'in_flight', item: newest }
  const queued = feed.facts.queue.at(-1)
  if (queued) return heldPrompt(queued.requestId, queued.text)
  return retractablePrompt(feed, lastCrowbarPrompt(feed))
}
