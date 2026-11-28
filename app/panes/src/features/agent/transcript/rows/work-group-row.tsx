import { memo } from 'react'
import { CaretRightIcon } from '@phosphor-icons/react'
import { useShallow } from 'zustand/react/shallow'
import { formatClock } from '@/features/agent/activity/lib/text-clock'
import { useWorkBlock } from '@/features/agent/hooks/use-work-block'
import { useChatStore } from '@/features/agent/stores/chat-store'
import { workedSeconds } from '@/features/agent/transcript/lib/work-groups'
import { WorkMembers } from '@/features/agent/transcript/rows/work-members'

const CARET_PX = 12

interface WorkGroupRowProps {
  chatId: string
  id: string
  members: string[]
  earlier?: string[]
  until?: string
  live?: boolean
  onHandedOver?: () => void
}

function WorkGroupRowBody(props: WorkGroupRowProps) {
  const { chatId, id, members, earlier, until, live, onHandedOver } = props
  const { open, toggle, mounted } = useWorkBlock(chatId, { members, earlier }, 'ledger', live)
  const items = useChatStore(
    useShallow((s) => members.map((member) => s.feeds[chatId]?.items.get(member))),
  )
  const held = items.filter((item) => item !== undefined)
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
        <span>{running ? 'Working' : `Worked for ${formatClock(workedSeconds(held, until))}`}</span>
        <span>
          · {members.length} {members.length === 1 ? 'step' : 'steps'}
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
