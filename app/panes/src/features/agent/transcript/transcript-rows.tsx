import { useState } from 'react'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import { FirstTurnDivider } from '@/features/agent/transcript/first-turn-divider'
import { OlderNotice } from '@/features/agent/transcript/older-notice'
import type { DisplayRow } from '@/features/agent/transcript/lib/layout/display-row'
import type { MessagePart } from '@/features/agent/transcript/lib/message/message-part'
import { compact } from '@/features/agent/transcript/lib/layout/row-places'
import { ROW_GAP } from '@/features/agent/transcript/lib/layout/row-reach'
import { TablesInStep } from '@/features/agent/transcript/lib/layout/tables-in-step'
import type { RowVirtualizer } from '@/features/agent/transcript/lib/layout/row-virtualizer'
import { isNotice } from '@/features/agent/transcript/rows/notice/marker-notice-words'
import { NoticeRow } from '@/features/agent/transcript/rows/notice/notice-row'
import { TranscriptRow } from '@/features/agent/transcript/rows/transcript-row'
import type { RowActions } from '@/features/agent/transcript/rows/row-actions'
import type { RowPlace } from '@/features/agent/transcript/rows/row-place'
import type { SlotNotice } from '@/sdk/slot/footer/slot-notice'

const NOTICE_GAP = 10

interface RowModel {
  rows: string[]
  itemOf: (id: string) => TranscriptItem | undefined
  places: Map<string, RowPlace>
  groups: Map<string, DisplayRow>
  parts: Map<string, MessagePart>
}

interface RowNotices {
  byRow: Map<string, SlotNotice[]>
  onAction: (notice: SlotNotice) => void
}

interface TranscriptRowsProps {
  chatId: string
  model: RowModel
  virtualizer: RowVirtualizer
  providers: AgentProvider[]
  actions: RowActions
  handover: { id: string | undefined; settle: () => void }
  notices: RowNotices
}

interface RowGapQuery {
  id: string
  next: string | undefined
  itemOf: (id: string) => TranscriptItem | undefined
  firstTurn: boolean
  part: MessagePart | undefined
}

function gapBelow({ id, next, itemOf, firstTurn, part }: RowGapQuery): number {
  if (part && !part.last) return 0
  const flush = !next || (compact(id, itemOf(id)) && compact(next, itemOf(next)))
  if (flush || firstTurn) return 0
  const noticeRun = !!next && isNotice(itemOf(id)) && isNotice(itemOf(next))
  return noticeRun ? NOTICE_GAP : ROW_GAP
}

const framed = (start: number, gap: number) =>
  ({
    position: 'absolute',
    top: 0,
    left: 0,
    width: '100%',
    transform: `translateY(${start}px)`,
    paddingBottom: gap,
  }) as const

function RowNoticeList({
  list,
  onAction,
}: {
  list: SlotNotice[]
  onAction: RowNotices['onAction']
}) {
  return list.map((notice, order) => (
    <NoticeRow key={`${notice.extensionId}:${order}`} notice={notice} onAction={onAction} />
  ))
}

function VirtualRow(props: TranscriptRowsProps & { index: number; start: number }) {
  const { rows, itemOf, places, groups, parts } = props.model
  const id = rows[props.index]
  if (!id) return null
  const place = places.get(id)
  const firstTurn = place?.firstTurn === true
  const part = parts.get(id)
  const gap = gapBelow({ id, next: rows[props.index + 1], itemOf, firstTurn, part })
  return (
    <div
      ref={props.virtualizer.measureElement}
      data-index={props.index}
      data-row={id}
      style={framed(props.start, gap)}
    >
      {props.index === 0 && <OlderNotice chatId={props.chatId} />}
      <TranscriptRow
        chatId={props.chatId}
        id={id}
        providers={props.providers}
        place={place}
        actions={props.actions}
        group={groups.get(id)}
        part={part}
        onHandedOver={id === props.handover.id ? props.handover.settle : undefined}
      />
      {firstTurn && <FirstTurnDivider />}
      <RowNoticeList list={props.notices.byRow.get(id) ?? []} onAction={props.notices.onAction} />
    </div>
  )
}

export function TranscriptRows(props: TranscriptRowsProps) {
  const { virtualizer, model } = props
  const [tables] = useState(() => new TablesInStep())
  return (
    <div
      className="virtual-rows"
      onScrollCapture={tables.follow}
      style={{ height: `${virtualizer.getTotalSize()}px` }}
    >
      {virtualizer.getVirtualItems().map((item) => (
        <VirtualRow
          key={model.rows[item.index] ?? item.index}
          {...props}
          index={item.index}
          start={item.start}
        />
      ))}
    </div>
  )
}
