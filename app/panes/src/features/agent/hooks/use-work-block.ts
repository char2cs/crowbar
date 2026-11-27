import { chatStore, expand, useChatStore } from '@/features/agent/stores/chat-store'
import type { Expansion } from '@/features/agent/stores/lib/expansion'

interface WorkBlock {
  members: string[]
  earlier?: string[]
}

type Marks = Record<string, Expansion> | undefined

const blockKey = (id: string) => `g:${id}`

function expansionOf(marks: Marks, { members, earlier = [] }: WorkBlock): Expansion | undefined {
  const markOf = (id: string) => marks?.[blockKey(id)]
  const own = members.map(markOf).find((mark) => mark !== undefined)
  if (own) return own
  const handing = earlier.reduce<string | undefined>(
    (last, id) => (markOf(id)?.handedOn ? id : last),
    undefined,
  )
  return handing ? markOf(handing) : undefined
}

export function useWorkBlock(chatId: string, block: WorkBlock, reach: 'live' | 'ledger') {
  const open = useChatStore((s) => expansionOf(s.expanded[chatId], block)?.open)
  const toggle = () => {
    const held = expansionOf(chatStore.getState().expanded[chatId], block)
    const next = { open: !held?.open, handedOn: reach === 'live' || held?.handedOn }
    expand(chatId, Object.fromEntries(block.members.map((id) => [blockKey(id), next])))
  }
  return { open, toggle }
}
