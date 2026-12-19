import { memo, useState } from 'react'
import { CaretRightIcon, CheckIcon, CircleDashedIcon, StopIcon, XIcon } from '@phosphor-icons/react'
import type { Icon } from '@phosphor-icons/react'
import { FlickerSpinner } from '@/components/ui/spinner/flicker-spinner'
import { formatClock, useTextClock } from '@/features/agent/activity/lib/text-clock'
import { useChatItem, useScopedRows } from '@/features/agent/hooks/chat/use-chat-feed'
import { useSubagentAction } from '@/features/agent/hooks/work/use-subagent-action'
import { SubagentIcon } from '@/features/agent/shared/agent-icons'
import type { SubagentItem } from '@/features/agent/stores/item/work/subagent-item'
import type { DisplayRow } from '@/features/agent/transcript/lib/row/display-row'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'
import { TextRow } from '@/features/agent/transcript/rows/message/text-row'
import { AskRow, ToolRow } from '@/features/agent/transcript/rows/work/tool-row'
import { ShowFull } from '@/features/agent/transcript/rows/show-full'
import { WorkGroupRow } from '@/features/agent/transcript/rows/work/work-group-row'

const GLYPH_SIZE = 12
const MS_PER_SECOND = 1000
const TOKENS_PER_THOUSAND = 1000

interface Outcome {
  kind: string
  text: string
  Glyph: Icon
}

const OUTCOMES: Partial<Record<SubagentItem['status'], Outcome>> = {
  failed: { kind: 'failed', text: 'Failed', Glyph: XIcon },
  interrupted: { kind: 'stopped', text: 'Stopped', Glyph: StopIcon },
  abandoned: { kind: 'unavailable', text: 'Result unavailable', Glyph: CircleDashedIcon },
}

const tokens = (n: number) =>
  n >= TOKENS_PER_THOUSAND ? `${Math.round(n / TOKENS_PER_THOUSAND)}k` : String(n)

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
  return ms > 0 ? formatClock(Math.round(ms / MS_PER_SECOND)) : ''
}

function Entry({ chatId, row }: { chatId: string; row: DisplayRow }) {
  const item = useChatItem(chatId, row.id)
  const { id, members, earlier, until } = row
  if (members) {
    return (
      <WorkGroupRow
        chatId={chatId}
        id={id}
        members={members}
        earlier={earlier}
        until={until}
        live={row.open}
      />
    )
  }
  switch (item?.kind) {
    case 'tool':
      return <ToolRow chatId={chatId} item={item} />
    case 'text':
      return <TextRow chatId={chatId} item={item} firstReply={false} turnbar={false} />
    case 'ask':
      return <AskRow item={item} />
    case 'subagent':
      return <SubagentCard chatId={chatId} id={id} />
    default:
      return null
  }
}

function Work({ chatId, scope, live }: { chatId: string; scope: string; live: boolean }) {
  const rows = useScopedRows(chatId, { scope, live })
  return (
    <div className="subagent-work">
      {rows.map((row) => (
        <Entry key={row.id} chatId={chatId} row={row} />
      ))}
    </div>
  )
}

function StatusGlyph({ live, outcome }: { live: boolean; outcome?: Outcome }) {
  if (live) return <FlickerSpinner className="size-3" />
  if (outcome) return <outcome.Glyph size={GLYPH_SIZE} className="tool-glyph" />
  return <CheckIcon size={GLYPH_SIZE} className="tool-glyph" />
}

function SubagentHead({
  card,
  live,
  clockRef,
}: {
  card: SubagentItem
  live: boolean
  clockRef: ReturnType<typeof useTextClock>
}) {
  const usage = live ? '' : spent(card)
  const outcome = OUTCOMES[card.status]
  return (
    <>
      <StatusGlyph live={live} outcome={outcome} />
      <SubagentIcon size={GLYPH_SIZE} />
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
}

function SubagentHeader({
  card,
  live,
  clockRef,
  open,
  onToggle,
}: {
  card: SubagentItem
  live: boolean
  clockRef: ReturnType<typeof useTextClock>
  open: boolean
  onToggle: () => void
}) {
  const head = <SubagentHead card={card} live={live} clockRef={clockRef} />
  if (!card.scope) return <div className="subagent-head">{head}</div>
  return (
    <button type="button" className="subagent-head" aria-expanded={open} onClick={onToggle}>
      {head}
      <span className="tool-row-toggle" aria-hidden="true">
        <CaretRightIcon size={GLYPH_SIZE} />
      </span>
    </button>
  )
}

function SubagentResult({
  chatId,
  card,
  result,
}: {
  chatId: string
  card: SubagentItem
  result: string
}) {
  return (
    <div className="subagent-result" data-testid="agent-subagent-result">
      <MarkdownMessageStatic variant="chat">{result}</MarkdownMessageStatic>
      <ShowFull chatId={chatId} id={card.id} fullSeq={card.fullSeq} what="result" />
    </div>
  )
}

function SubagentCardBody({ chatId, id }: { chatId: string; id: string }) {
  const card = useChatItem<SubagentItem>(chatId, id)
  const [open, setOpen] = useState(false)
  const live = card?.status === 'starting' || card?.status === 'running'
  const action = useSubagentAction(chatId, live ? card?.scope : undefined)
  const clockRef = useTextClock(live ? card?.startedAt : undefined, formatClock)
  if (card?.kind !== 'subagent') return null
  return (
    <article
      className="row subagent-card"
      data-row-id={card.id}
      data-testid="agent-subagent-card"
      data-status={card.status}
    >
      <div className="assistant">
        <SubagentHeader
          card={card}
          live={live}
          clockRef={clockRef}
          open={open}
          onToggle={() => setOpen((o) => !o)}
        />
        {live && (
          <p className="subagent-action" data-testid="agent-subagent-action">
            ▸ {action}
          </p>
        )}
        {live && card.parentWaiting && <p className="subagent-waiting">Parent waiting…</p>}
        {open && card.scope && <Work chatId={chatId} scope={card.scope} live={live} />}
        {open && card.result && <SubagentResult chatId={chatId} card={card} result={card.result} />}
      </div>
    </article>
  )
}

export const SubagentCard = memo(SubagentCardBody)
