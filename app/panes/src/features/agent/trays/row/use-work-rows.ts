import { useMemo } from 'react'
import { useShallow } from 'zustand/react/shallow'
import { useChatShells } from '@/features/agent/hooks/chat/use-chat-shells'
import { subagentAction } from '@/features/agent/hooks/work/use-subagent-action'
import { useChatStore } from '@/features/agent/stores/chat-store'
import type { ChatFeed } from '@/features/agent/stores/prompt/chat-feed'
import type { ShellItem } from '@/features/agent/stores/item/work/shell-item'
import type { SubagentItem } from '@/features/agent/stores/item/work/subagent-item'
import { shellRow } from '@/features/agent/trays/row/shell-rows'
import type { TrayRow } from '@/features/agent/trays/row/tray-row'

const FIELDS = 7

const RUNNING = 'running'
const FAILED = 'failed'
const STOPPED = 'stopped'

const ENDED: Record<string, TrayRow['status']> = {
  done: 'done',
  failed: FAILED,
  interrupted: STOPPED,
  abandoned: STOPPED,
}

function endNote(card: SubagentItem): string {
  const uses = card.usage?.toolUses
  const said = card.status === FAILED ? card.result?.trim().split('\n')[0] : undefined
  const word = card.status === 'done' || card.status === FAILED ? card.status : STOPPED
  const extra = said || (uses ? `${uses} tool ${uses === 1 ? 'use' : 'uses'}` : '')
  return extra ? `${word} · ${extra}` : word
}

function words(card: SubagentItem, ended: string, fallback: string): [string, string] {
  const given = card.type ? card.title : ''
  const detail = [given, ended].filter(Boolean).join(' · ') || fallback
  return [card.type || card.title, detail]
}

type Tuple = [string, string, string, string, string, string, string]

function toRow(fields: string[]): TrayRow {
  const [id, label, detail, startedAt, status, endedAt, hint] = fields as Tuple
  return {
    id,
    kind: 'subagent',
    label,
    detail,
    hint: hint || undefined,
    status: ENDED[status] ?? RUNNING,
    startedAt,
    endedAt: endedAt || undefined,
  }
}

function flatRows(feed: ChatFeed | undefined): string[] {
  const live = (feed?.facts.liveSubagents ?? []).map((id) => feed?.items.get(id) as SubagentItem)
  const turn = live.at(-1)?.turnId
  const ended = live.length
    ? (feed?.order ?? [])
        .map((id) => feed?.items.get(id))
        .filter(
          (item): item is SubagentItem =>
            item?.kind === 'subagent' && item.turnId === turn && !!ENDED[item.status],
        )
    : []
  return [
    ...live.flatMap((card) => [
      card.id,
      ...words(card, '', subagentAction(feed, card.scope)),
      card.startedAt,
      RUNNING,
      '',
      subagentAction(feed, card.scope),
    ]),
    ...ended.flatMap((card) => [
      card.id,
      ...words(card, endNote(card), ''),
      card.startedAt,
      card.status,
      card.endedAt ?? '',
      '',
    ]),
  ]
}

function arrange(flat: string[], shells: ShellItem[]): TrayRow[] {
  const rows = Array.from({ length: flat.length / FIELDS }, (_, n) =>
    toRow(flat.slice(n * FIELDS, (n + 1) * FIELDS)),
  )
  const running = (row: TrayRow) => row.status === RUNNING
  const tracked = shells.map(shellRow)
  const all = [...rows, ...tracked.filter(running), ...tracked.filter((row) => !running(row))]
  return all.some(running) ? all : []
}

export function useWorkRows(chatId: string): TrayRow[] {
  const flat = useChatStore(useShallow((s) => flatRows(s.feeds[chatId])))
  const shells = useChatShells(chatId)
  return useMemo(() => arrange(flat, shells), [flat, shells])
}
