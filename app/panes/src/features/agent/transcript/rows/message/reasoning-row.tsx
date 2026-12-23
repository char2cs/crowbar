import { memo } from 'react'
import { CaretRightIcon } from '@phosphor-icons/react'
import { toggleRow, useRowOpen } from '@/features/agent/stores/chat-store'
import type { ReasoningItem } from '@/features/agent/stores/item/dialogue/reasoning-item'
import { ShowFull } from '@/features/agent/transcript/rows/show-full'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'

const MS_PER_SECOND = 1000
const CARET_SIZE = 12

function ReasoningRowBody({ chatId, item }: { chatId: string; item: ReasoningItem }) {
  const open = useRowOpen(chatId, item.id)
  const seconds = Math.round(
    (Date.parse(item.endedAt) - Date.parse(item.startedAt)) / MS_PER_SECOND,
  )
  const label = seconds > 0 ? `Thought for ${seconds}s` : 'Thought'
  return (
    <article className="row reasoning-row" data-row-id={item.id}>
      <div className="assistant">
        <button
          type="button"
          className="reasoning-toggle"
          aria-expanded={open}
          onClick={() => toggleRow(chatId, item.id)}
        >
          {label}
          <CaretRightIcon size={CARET_SIZE} />
        </button>
        {open && (
          <MarkdownMessageStatic variant="chat" className="reasoning-text">
            {item.text}
          </MarkdownMessageStatic>
        )}
        {open && <ShowFull chatId={chatId} id={item.id} fullSeq={item.fullSeq} what="text" />}
      </div>
    </article>
  )
}

export const ReasoningRow = memo(ReasoningRowBody)
