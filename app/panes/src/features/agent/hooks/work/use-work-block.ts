import { useMemo, useState } from 'react'
import { chatStore, expand, useChatStore } from '@/features/agent/stores/chat-store'
import type { ChatStoreState } from '@/features/agent/stores/chat-store-state'
import type { Expansion } from '@/features/agent/stores/prompt/expansion'

interface WorkBlock {
  members: string[]
  earlier?: string[]
}

type Marks = Record<string, Expansion> | undefined

const blockKey = (id: string) => `g:${id}`

function expansionOf(marks: Marks, { members, earlier = [] }: WorkBlock): Expansion | undefined {
  if (!marks) return undefined
  const own = members.find((id) => marks[blockKey(id)])
  if (own !== undefined) return marks[blockKey(own)]
  for (let at = earlier.length - 1; at >= 0; at--) {
    const mark = marks[blockKey(earlier[at] ?? '')]
    if (mark?.handedOn) return mark
  }
  return undefined
}

function openSelector(chatId: string, block: WorkBlock) {
  let seen: Marks
  let open: boolean | undefined
  return (s: ChatStoreState) => {
    const marks = s.expanded[chatId]
    if (marks === seen) return open
    seen = marks
    open = expansionOf(marks, block)?.open
    return open
  }
}

export function useWorkBlock(
  chatId: string,
  block: WorkBlock,
  reach: 'live' | 'ledger',
  openByDefault = false,
) {
  const { members, earlier } = block
  const select = useMemo(
    () => openSelector(chatId, { members, earlier }),
    [chatId, members, earlier],
  )
  const marked = useChatStore(select)
  const open = marked ?? (openByDefault || undefined)
  const [opened, setOpened] = useState(open === true)
  if (open && !opened) setOpened(true)
  const toggle = () => {
    const held = expansionOf(chatStore.getState().expanded[chatId], block)
    const shown = held?.open ?? openByDefault
    const next = { open: !shown, handedOn: reach === 'live' || held?.handedOn }
    expand(chatId, Object.fromEntries(block.members.map((id) => [blockKey(id), next])))
  }
  return { open, toggle, mounted: opened || open === true }
}
