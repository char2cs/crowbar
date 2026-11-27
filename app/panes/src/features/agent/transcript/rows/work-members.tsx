import { memo } from 'react'
import { useShallow } from 'zustand/react/shallow'
import { useChatStore } from '@/features/agent/stores/chat-store'
import { ReasoningRow } from '@/features/agent/transcript/rows/reasoning-row'
import { ToolRow } from '@/features/agent/transcript/rows/tool-row'

function WorkMembersBody({ chatId, members }: { chatId: string; members: string[] }) {
  const items = useChatStore(
    useShallow((s) => members.map((member) => s.feeds[chatId]?.items.get(member))),
  )
  return items.map((item) => {
    if (item?.kind === 'tool') return <ToolRow key={item.id} chatId={chatId} item={item} />
    if (item?.kind === 'reasoning') {
      return <ReasoningRow key={item.id} chatId={chatId} item={item} />
    }
    return null
  })
}

export const WorkMembers = memo(WorkMembersBody)
