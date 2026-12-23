import { useMemo, useState } from 'react'
import type { ComposerFacts } from '@/features/agent/chat/input/composer-facts'
import { useShallow } from 'zustand/react/shallow'
import { useFeedStatus, useLiveReasoning } from '@/features/agent/hooks/chat/use-chat-feed'
import { chatStore, useChatStore } from '@/features/agent/stores/chat-store'
import type { ChatStoreState } from '@/features/agent/stores/chat-store-state'
import type { ItemMap } from '@/features/agent/stores/item/item-map'
import { userItemId } from '@/features/agent/stores/item/transcript-items'
import type { AskItem } from '@/features/agent/stores/item/work/ask-item'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { ToolItem } from '@/features/agent/stores/item/work/tool-item'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import type { WorkingLineProps } from '@/features/agent/activity/working-line-props'

export const isBlankChat = (facts: ComposerFacts, queued: number) =>
  facts.empty && queued === 0 && facts.status === 'live'

const lastOf = (feed: ChatFeed | undefined) => feed?.items.get(feed.order.at(-1) ?? '')

const TOOL_LOOKBACK = 50

function isForegroundRunningTool(item: TranscriptItem | undefined): item is ToolItem {
  if (item?.kind !== 'tool' || item.status !== 'running') return false
  return item.family !== 'meta' && item.family !== 'plan'
}

function runningTool(order: string[], items: ItemMap, turn: string): ToolItem | undefined {
  const floor = Math.max(0, order.length - TOOL_LOOKBACK)
  for (let i = order.length - 1; i >= floor; i--) {
    const item = items.get(order[i] ?? '')
    if (item?.kind === 'user') continue
    if (item?.turnId !== turn) break
    if (isForegroundRunningTool(item)) return item
  }
  return undefined
}

const NO_ASKS: AskItem[] = []

function pendingAsks(feed: ChatFeed | undefined): AskItem[] {
  const ids = feed?.facts.openAsks ?? []
  if (!feed || ids.length === 0) return NO_ASKS
  return ids
    .map((id) => feed.items.get(id))
    .filter((item): item is AskItem => item?.kind === 'ask' && item.choice.pending)
}

function earliestPending(feed: ChatFeed): string | null {
  const times = Object.entries(feed.facts.prompts).flatMap(([requestId, fact]) => {
    const at = fact.state === 'pending' && feed.items.get(userItemId(requestId, fact.seq))?.at
    return at ? [at] : []
  })
  return times.reduce<string | null>((first, at) => (first && first < at ? first : at), null)
}

function heldSinceMemo() {
  let read: ChatFeed['facts']['prompts'] | undefined
  let since: string | undefined
  return (feed: ChatFeed | undefined): string | undefined => {
    if (!feed) return undefined
    if (feed.facts.prompts !== read) {
      read = feed.facts.prompts
      since = earliestPending(feed) ?? undefined
    }
    return since
  }
}

export function useComposerFacts(chatId: string): ComposerFacts {
  const feedOf = (s: ChatStoreState) => s.feeds[chatId]
  const status = useFeedStatus(chatId)
  const working = useChatStore((s) => {
    const feed = feedOf(s)
    const { running, liveSubagents } = feed?.facts ?? {}
    return running != null || (feed?.liveTail.length ?? 0) > 0 || (liveSubagents?.length ?? 0) > 0
  })
  const plan = useChatStore((s) => feedOf(s)?.facts.plan[''])
  const compacting = useChatStore((s) => feedOf(s)?.facts.compacting ?? false)
  const efforts = useChatStore((s) => feedOf(s)?.facts.efforts)
  const effort = useMemo(() => Object.values(efforts ?? {}).at(-1) ?? '', [efforts])
  const empty = useChatStore((s) => !feedOf(s)?.order.length && !feedOf(s)?.liveTail.length)
  const asks = useChatStore(useShallow((s) => pendingAsks(feedOf(s))))
  return { status, working, compacting, plan, asks, latestEffort: effort, empty }
}

export function useWorkingLineFacts(chatId: string): WorkingLineProps {
  const feedOf = (s: ChatStoreState) => s.feeds[chatId]
  const reasoning = useLiveReasoning(chatId)
  const running = useChatStore((s) => feedOf(s)?.facts.running)
  const activeTodo = useChatStore(
    (s) => feedOf(s)?.facts.plan['']?.find((step) => step.status === 'active')?.text,
  )
  const agents = useChatStore((s) => feedOf(s)?.facts.liveSubagents.length ?? 0)
  const compacting = useChatStore((s) => feedOf(s)?.facts.compacting ?? false)
  const asking = useChatStore((s) => pendingAsks(feedOf(s)).length > 0)
  const stopTurn = useChatStore((s) => feedOf(s)?.facts.stopping)
  const liveTail = useChatStore((s) => feedOf(s)?.liveTail.length ?? 0)
  const textStreaming = useChatStore((s) => {
    const last = lastOf(feedOf(s))
    return last?.kind === 'text' && !last.settled
  })
  const activeTool = useChatStore((s) => {
    const feed = feedOf(s)
    const turn = feed?.facts.running?.turnId
    return feed && turn ? runningTool(feed.order, feed.items, turn) : undefined
  })
  const enteredAt = useChatStore((s) => {
    const newest = s.outbox[chatId]?.at(-1)
    return newest?.state === 'sending' ? newest.enteredAt : undefined
  })
  const [heldSince] = useState(heldSinceMemo)
  const held = useChatStore((s) => (feedOf(s)?.facts.running ? undefined : heldSince(feedOf(s))))
  const working = running != null || liveTail > 0 || agents > 0
  return {
    working: working || enteredAt !== undefined || held !== undefined,
    since: running?.startedAt ?? enteredAt ?? held,
    compacting,
    asking,
    activeTodo,
    activeTool,
    agents,
    reasoning,
    streaming: liveTail > 0 || textStreaming,
    stopping: running != null && stopTurn === running.turnId,
  }
}

const isPromptOrigin = (origin: string | undefined) => origin === 'crowbar' || origin === 'provider'

function collectPromptTexts(feed: ChatFeed): string[] {
  return feed.order.flatMap((id) => {
    const item = feed.items.get(id)
    return item?.kind === 'user' && isPromptOrigin(item.origin) ? [item.text] : []
  })
}

export function promptTextsMemo() {
  let read: string[] | undefined
  let texts: string[] = []
  return (chatId: string): string[] => {
    const feed = chatStore.getState().feeds[chatId]
    if (!feed) return []
    if (feed.order !== read) {
      read = feed.order
      texts = collectPromptTexts(feed)
    }
    return texts
  }
}
