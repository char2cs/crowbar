import { memo, useMemo, useState } from 'react'
import { CaretRightIcon, CheckIcon, CircleDashedIcon, StopIcon, XIcon } from '@phosphor-icons/react'
import type { Icon } from '@phosphor-icons/react'
import { FlickerSpinner } from '@/components/ui/flicker-spinner'
import { formatClock, useTextClock } from '@/features/agent/activity/lib/text-clock'
import { useChatItem, useChatItems } from '@/features/agent/hooks/use-chat-feed'
import { useSubagentAction } from '@/features/agent/hooks/use-subagent-action'
import { SubagentIcon } from '@/features/agent/shared/agent-icons'
import { useChatStore } from '@/features/agent/stores/chat-store'
import { ItemMap } from '@/features/agent/stores/lib/item-map'
import type { SubagentItem } from '@/features/agent/stores/lib/transcript-items'
import { workRows } from '@/features/agent/transcript/lib/work-groups'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/markdown-message-static'
import { TextRow } from '@/features/agent/transcript/rows/text-row'
import { AskRow, ToolRow } from '@/features/agent/transcript/rows/tool-row'
import { ShowFull } from '@/features/agent/transcript/rows/show-full'
import { WorkGroupRow } from '@/features/agent/transcript/rows/work-group-row'
import { WorkMembers } from '@/features/agent/transcript/rows/work-members'

const NO_IDS: string[] = []

const OUTCOMES: Partial<
  Record<SubagentItem['status'], { kind: string; text: string; Glyph: Icon }>
> = {
  failed: { kind: 'failed', text: 'Failed', Glyph: XIcon },
  interrupted: { kind: 'stopped', text: 'Stopped', Glyph: StopIcon },
  abandoned: { kind: 'unavailable', text: 'Result unavailable', Glyph: CircleDashedIcon },
}

const tokens = (n: number) => (n >= 1000 ? `${Math.round(n / 1000)}k` : String(n))

function spent(card: SubagentItem): string {
  const parts: string[] = []
  const uses = card.usage?.toolUses
  if (uses) parts.push(`${uses} tool ${uses === 1 ? 'use' : 'uses'}`)
  if (card.usage?.tokens) parts.push(`${tokens(card.usage.tokens)} tokens`)
  return parts.join(' · ')
}

function took(card: SubagentItem): string {
  const ms =
    card.usage?.durationMs ??
    (card.endedAt ? Date.parse(card.endedAt) - Date.parse(card.startedAt) : 0)
  return ms > 0 ? formatClock(Math.round(ms / 1000)) : ''
}

function Work({ chatId, scope, live }: { chatId: string; scope: string; live: boolean }) {
  const ids = useChatStore((s) => s.feeds[chatId]?.scoped[scope] ?? NO_IDS)
  const items = useChatItems(chatId)
  const rows = useMemo(() => {
    const map = items ?? ItemMap.empty
    const openTurn = live ? (map.get(ids.at(-1) ?? '')?.turnId ?? null) : null
    return workRows(ids, map, openTurn)
  }, [ids, items, live])
  return (
    <div className="subagent-work">
      {rows.map((row) => {
        if (row.members) {
          return row.open ? (
            <WorkMembers key={row.id} chatId={chatId} members={row.members} />
          ) : (
            <WorkGroupRow
              key={row.id}
              chatId={chatId}
              id={row.id}
              members={row.members}
              until={row.until}
            />
          )
        }
        const item = items?.get(row.id)
        switch (item?.kind) {
          case 'tool':
            return <ToolRow key={row.id} chatId={chatId} item={item} />
          case 'text':
            return (
              <TextRow
                key={row.id}
                chatId={chatId}
                item={item}
                firstReply={false}
                turnbar={false}
              />
            )
          case 'ask':
            return <AskRow key={row.id} item={item} />
          case 'subagent':
            return <SubagentCard key={row.id} chatId={chatId} id={row.id} />
          default:
            return null
        }
      })}
    </div>
  )
}

function SubagentCardBody({ chatId, id }: { chatId: string; id: string }) {
  const card = useChatItem<SubagentItem>(chatId, id)
  const [open, setOpen] = useState(false)
  const action = useSubagentAction(chatId, card?.scope)
  const live = card?.status === 'starting' || card?.status === 'running'
  const clockRef = useTextClock(live ? card?.startedAt : undefined, formatClock)
  if (card?.kind !== 'subagent') return null
  const usage = live ? '' : spent(card)
  const outcome = OUTCOMES[card.status]
  const head = (
    <>
      {live ? (
        <FlickerSpinner className="size-3" />
      ) : outcome ? (
        <outcome.Glyph size={12} className="tool-glyph" />
      ) : (
        <CheckIcon size={12} className="tool-glyph" />
      )}
      <SubagentIcon size={12} />
      <span className="subagent-title">{card.title || card.type || 'Subagent'}</span>
      {card.type && card.title && <span className="subagent-type">{card.type}</span>}
      {(live || took(card)) && (
        <span className="subagent-clock" ref={clockRef}>
          {live ? '' : took(card)}
        </span>
      )}
      {usage && <span className="subagent-usage">· {usage}</span>}
      {outcome && (
        <span className="tool-call-state" data-outcome={outcome.kind}>
          {outcome.text}
          {card.status === 'failed' && !usage && !took(card) && ' · could not start'}
        </span>
      )}
    </>
  )
  return (
    <article
      className="row subagent-card"
      data-row-id={card.id}
      data-testid="agent-subagent-card"
      data-status={card.status}
    >
      <div className="assistant">
        {card.scope ? (
          <button
            type="button"
            className="subagent-head"
            aria-expanded={open}
            onClick={() => setOpen((o) => !o)}
          >
            {head}
            <span className="tool-row-toggle" aria-hidden="true">
              <CaretRightIcon size={12} />
            </span>
          </button>
        ) : (
          <div className="subagent-head">{head}</div>
        )}
        {live && (
          <p className="subagent-action" data-testid="agent-subagent-action">
            ▸ {action}
          </p>
        )}
        {live && card.parentWaiting && <p className="subagent-waiting">Parent waiting…</p>}
        {open && card.scope && <Work chatId={chatId} scope={card.scope} live={live} />}
        {open && card.result && (
          <div className="subagent-result" data-testid="agent-subagent-result">
            <MarkdownMessageStatic variant="chat">{card.result}</MarkdownMessageStatic>
            <ShowFull chatId={chatId} id={card.id} fullSeq={card.fullSeq} what="result" />
          </div>
        )}
      </div>
    </article>
  )
}

export const SubagentCard = memo(SubagentCardBody)
