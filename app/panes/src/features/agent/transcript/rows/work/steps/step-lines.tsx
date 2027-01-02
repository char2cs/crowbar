import { useMemo } from 'react'
import { CaretRightIcon } from '@phosphor-icons/react'
import type { EarlierWork } from '@/features/agent/api/feed/earlier-work'
import { useWorkBlock } from '@/features/agent/hooks/use-work-block'
import { useChatStore } from '@/features/agent/stores/chat-store'
import type { ChatStoreState } from '@/features/agent/stores/chat-store-state'
import type { ItemMap } from '@/features/agent/stores/item/item-map'
import { WorkMembers } from '@/features/agent/transcript/rows/work/work-members'

const CARET_PX = 12
const MOST_LINES = 5
const NOTHING = { ids: [] as string[], hidden: 0 }

interface StepLinesProps {
  chatId: string
  id: string
  members: string[]
  earlier?: string[]
  before?: EarlierWork
}

const isStep = (items: ItemMap, id: string) => {
  const item = items.get(id)
  return item?.kind === 'tool' && item.status === 'ok'
}

function lastSteps(members: string[], items: ItemMap, most: number) {
  const ids: string[] = []
  let first = 0
  for (let at = members.length - 1; at >= 0; at--) {
    const id = members[at] ?? ''
    if (!isStep(items, id)) continue
    if (ids.length === most) return { ids: ids.reverse(), hidden: first }
    ids.push(id)
    first = at
  }
  return { ids: ids.reverse(), hidden: 0 }
}

const sameIds = (a: string[], b: string[]) =>
  a.length === b.length && a.every((id, i) => id === b[i])

function stepSelector(chatId: string, members: string[], most: number) {
  let seen: ItemMap | undefined
  let held = NOTHING
  return (s: ChatStoreState) => {
    const items = s.feeds[chatId]?.items
    if (!items || items === seen) return held
    seen = items
    const next = lastSteps(members, items, most)
    if (next.hidden !== held.hidden || !sameIds(next.ids, held.ids)) held = next
    return held
  }
}

function useSteps(chatId: string, members: string[], most: number) {
  const select = useMemo(() => stepSelector(chatId, members, most), [chatId, members, most])
  return useChatStore(select)
}

export function StepLines({ chatId, id, members, earlier, before }: StepLinesProps) {
  const { open, toggle } = useWorkBlock(chatId, { members, earlier }, 'live')
  const last = useSteps(chatId, members, MOST_LINES)
  const all = useSteps(chatId, members, open ? members.length : MOST_LINES)
  const hidden = last.hidden + (before?.steps ?? 0)
  if (last.ids.length === 0) return null
  return (
    <article className="row step-lines" data-row-id={id} data-testid="agent-step-lines">
      {last.hidden > 0 && (
        <button
          type="button"
          className="step-lines-earlier"
          aria-expanded={open ?? false}
          onClick={toggle}
        >
          {hidden} earlier {hidden === 1 ? 'step' : 'steps'}
          <CaretRightIcon size={CARET_PX} className="work-caret" />
        </button>
      )}
      <WorkMembers chatId={chatId} members={all.ids} />
    </article>
  )
}
