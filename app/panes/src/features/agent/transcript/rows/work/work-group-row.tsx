import { memo, useMemo } from 'react'
import { CaretRightIcon } from '@phosphor-icons/react'
import type { EarlierWork } from '@/features/agent/api/feed/earlier-work'
import { formatClock } from '@/features/agent/activity/lib/text-clock'
import { useWorkBlock } from '@/features/agent/hooks/use-work-block'
import { useChatStore } from '@/features/agent/stores/chat-store'
import type { ChatStoreState } from '@/features/agent/stores/chat-store-state'
import type { ItemMap } from '@/features/agent/stores/item/item-map'
import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import { workedSeconds } from '@/features/agent/transcript/lib/layout/work-groups'
import { WorkMembers } from '@/features/agent/transcript/rows/work/work-members'

const CARET_PX = 12
const NO_ITEMS: TranscriptItem[] = []

interface WorkGroupRowProps {
  chatId: string
  id: string
  members: string[]
  earlier?: string[]
  before?: EarlierWork
  until?: string
  live?: boolean
  onHandedOver?: () => void
}

function memberSelector(chatId: string, members: string[]) {
  let seen: ItemMap | undefined
  let held = NO_ITEMS
  return (s: ChatStoreState) => {
    const items = s.feeds[chatId]?.items
    if (items === seen) return held
    seen = items
    const next = members.flatMap((member) => items?.get(member) ?? [])
    const same = next.length === held.length && next.every((item, at) => item === held[at])
    if (!same) held = next
    return held
  }
}

function WorkGroupRowBody(props: WorkGroupRowProps) {
  const { chatId, id, members, earlier, before, until, live, onHandedOver } = props
  const { open, toggle, mounted } = useWorkBlock(chatId, { members, earlier }, 'ledger', live)
  const select = useMemo(() => memberSelector(chatId, members), [chatId, members])
  const held = useChatStore(select)
  const steps = members.length + (before?.steps ?? 0)
  const running = live || held.some((item) => item.kind === 'tool' && item.status === 'running')
  return (
    <article
      className="row stacked work-group"
      data-row-id={id}
      data-testid="agent-work-group"
      data-handover={onHandedOver ? true : undefined}
    >
      <button
        type="button"
        className="work-group-toggle"
        aria-expanded={open ?? false}
        onClick={toggle}
        onAnimationEnd={onHandedOver}
      >
        <span>
          {running
            ? 'Working'
            : `Worked for ${formatClock(workedSeconds(held, until, before?.since))}`}
        </span>
        <span>
          · {steps} {steps === 1 ? 'step' : 'steps'}
        </span>
        <span className="work-group-grow" />
        <CaretRightIcon size={CARET_PX} className="work-caret" />
      </button>
      <div className="work-group-fold" data-open={open || undefined}>
        <div>{mounted && <WorkMembers chatId={chatId} members={members} />}</div>
      </div>
    </article>
  )
}

export const WorkGroupRow = memo(WorkGroupRowBody)
