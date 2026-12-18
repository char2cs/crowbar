import { memo } from 'react'
import type { AgentProvider } from '@/features/agent/api/agent-provider'
import { useChatItem } from '@/features/agent/hooks/use-chat-feed'
import { useChatStore } from '@/features/agent/stores/chat-store'
import type { MarkerItem } from '@/features/agent/stores/lib/marker-item'
import type { TextItem } from '@/features/agent/stores/lib/text-item'
import type { TranscriptItem } from '@/features/agent/stores/lib/transcript-item'
import type { UserItem } from '@/features/agent/stores/lib/user-item'
import type { DisplayRow } from '@/features/agent/transcript/lib/display-row'
import { MarkerRow } from '@/features/agent/transcript/rows/marker-row'
import { PlanRow } from '@/features/agent/transcript/rows/plan-row'
import { ReasoningRow } from '@/features/agent/transcript/rows/reasoning-row'
import type { RowActions } from '@/features/agent/transcript/rows/row-actions'
import type { RowPlace } from '@/features/agent/transcript/rows/row-place'
import { SubagentCard } from '@/features/agent/transcript/rows/subagent-card'
import { TextRow } from '@/features/agent/transcript/rows/text-row'
import { AskRow, ToolRow } from '@/features/agent/transcript/rows/tool-row'
import { UserRow } from '@/features/agent/transcript/rows/user-row'
import { WorkGroupRow } from '@/features/agent/transcript/rows/work-group-row'

const FACT = { provider: 'providers', effort: 'efforts', model: 'models' } as const

function useTurnFact(
  chatId: string,
  turnId: string | undefined,
  fact: (typeof FACT)[keyof typeof FACT],
) {
  return useChatStore((s) => (turnId ? s.feeds[chatId]?.facts[fact][turnId] : undefined))
}

interface ConversationRowProps {
  chatId: string
  providers: AgentProvider[]
  actions: RowActions
  place?: RowPlace
}

function PromptItemRow({
  chatId,
  id,
  item,
  providers,
  place,
  actions,
}: ConversationRowProps & { id: string; item?: UserItem }) {
  const provider = useTurnFact(chatId, item?.turnId, FACT.provider)
  if (!item && !id.startsWith('p:')) return null
  return (
    <UserRow
      chatId={chatId}
      id={id}
      item={item}
      providers={providers}
      provider={provider}
      firstTurn={place?.firstTurn ?? false}
      actions={actions}
    />
  )
}

function TextItemRow({
  chatId,
  item,
  place,
}: {
  chatId: string
  item: TextItem
  place?: RowPlace
}) {
  const effort = useTurnFact(chatId, item.turnId, FACT.effort)
  const model = useTurnFact(chatId, item.turnId, FACT.model)
  return (
    <TextRow
      chatId={chatId}
      item={item}
      effort={effort}
      model={model}
      firstReply={place?.firstReply ?? false}
      turnbar={place?.turnbar ?? false}
    />
  )
}

function MarkerItemRow({
  chatId,
  item,
  providers,
  actions,
}: Omit<ConversationRowProps, 'place'> & { item: MarkerItem }) {
  const provider = useTurnFact(chatId, item.turnId, FACT.provider)
  return (
    <MarkerRow
      chatId={chatId}
      item={item}
      providers={providers}
      actions={actions}
      provider={provider}
    />
  )
}

type ActivityItem = Exclude<TranscriptItem, UserItem | TextItem | MarkerItem>

function ActivityRow({ chatId, item }: { chatId: string; item: ActivityItem }) {
  switch (item.kind) {
    case 'tool':
      return <ToolRow chatId={chatId} item={item} />
    case 'ask':
      return <AskRow item={item} />
    case 'subagent':
      return <SubagentCard chatId={chatId} id={item.id} />
    case 'reasoning':
      return <ReasoningRow chatId={chatId} item={item} />
    case 'plan':
      return <PlanRow item={item} />
  }
}

function TranscriptRowBody({
  chatId,
  id,
  providers,
  place,
  actions,
  group,
  onHandedOver,
}: {
  chatId: string
  id: string
  providers: AgentProvider[]
  place?: RowPlace
  actions: RowActions
  group?: DisplayRow
  onHandedOver?: () => void
}) {
  const item = useChatItem(chatId, id)
  if (group?.members) {
    const { members, earlier, until } = group
    return (
      <WorkGroupRow
        chatId={chatId}
        id={id}
        members={members}
        earlier={earlier}
        until={until}
        onHandedOver={onHandedOver}
      />
    )
  }
  const conversation = { chatId, providers, actions, place }
  switch (item?.kind) {
    case undefined:
    case 'user':
      return <PromptItemRow {...conversation} id={id} item={item} />
    case 'text':
      return <TextItemRow chatId={chatId} item={item} place={place} />
    case 'marker':
      return <MarkerItemRow {...conversation} item={item} />
    case 'tool':
    case 'ask':
    case 'subagent':
    case 'reasoning':
    case 'plan':
      return <ActivityRow chatId={chatId} item={item} />
  }
}

export const TranscriptRow = memo(TranscriptRowBody)
