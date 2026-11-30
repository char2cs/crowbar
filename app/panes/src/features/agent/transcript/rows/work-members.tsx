import { memo } from 'react'
import { useChatItem } from '@/features/agent/hooks/use-chat-feed'
import { ReasoningRow } from '@/features/agent/transcript/rows/reasoning-row'
import { ToolRow } from '@/features/agent/transcript/rows/tool-row'

function Member({ chatId, id }: { chatId: string; id: string }) {
  const item = useChatItem(chatId, id)
  if (item?.kind === 'tool') return <ToolRow chatId={chatId} item={item} />
  if (item?.kind === 'reasoning') return <ReasoningRow chatId={chatId} item={item} />
  return null
}

function WorkMembersBody({ chatId, members }: { chatId: string; members: string[] }) {
  return members.map((member) => <Member key={member} chatId={chatId} id={member} />)
}

export const WorkMembers = memo(WorkMembersBody)
