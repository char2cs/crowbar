import { useChatStore } from '@/features/agent/stores/chat-store'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { ToolItem } from '@/features/agent/stores/item/work/tool-item'
import { labelText, liveLabel } from '@/features/agent/transcript/lib/tool/tool-label'

const HIDDEN_FAMILIES: readonly string[] = ['meta', 'plan']

function visibleTool(feed: ChatFeed | undefined, id: string): ToolItem | undefined {
  const item = feed?.items.get(id)
  if (item?.kind !== 'tool') return undefined
  return HIDDEN_FAMILIES.includes(item.family) ? undefined : item
}

export function subagentAction(feed: ChatFeed | undefined, scope: string | undefined): string {
  const ids = scope ? (feed?.scoped[scope] ?? []) : []
  const tools = [...ids].reverse().flatMap((id) => visibleTool(feed, id) ?? [])
  const running = tools.find((tool) => tool.status === 'running')
  if (running) return liveLabel(running)
  const newest = tools[0]
  return newest ? labelText(newest) : 'Thinking…'
}

export function useSubagentAction(chatId: string, scope: string | undefined): string {
  return useChatStore((s) => subagentAction(s.feeds[chatId], scope))
}
