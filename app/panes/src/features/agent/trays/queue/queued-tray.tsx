import { XIcon } from '@phosphor-icons/react'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { PencilIcon } from '@/features/agent/shared/agent-icons'
import { discardPrompt } from '@/features/agent/stores/outbox/chat-outbox'
import type { OutboxItem } from '@/features/agent/stores/item/work/outbox-item'

const EDIT_ICON_PX = 14
const REMOVE_ICON_PX = 13

function QueuedRow({
  chatId,
  item,
  alone,
  onEdit,
}: {
  chatId: string
  item: OutboxItem
  alone: boolean
  onEdit: (text: string) => void
}) {
  const edit = () => {
    discardPrompt(chatId, item.requestId)
    onEdit(item.text)
  }
  const remove = () => discardPrompt(chatId, item.requestId)
  return (
    <li>
      {alone && <span className="tray-label">Queued</span>}
      <span className="tray-text">{item.text}</span>
      <WithTooltip
        content="Edit"
        trigger={
          <button
            type="button"
            className="tray-remove"
            aria-label="Edit queued message"
            onClick={edit}
          >
            <PencilIcon size={EDIT_ICON_PX} />
          </button>
        }
      />
      <WithTooltip
        content="Remove"
        trigger={
          <button
            type="button"
            className="tray-remove"
            aria-label="Remove queued message"
            onClick={remove}
          >
            <XIcon size={REMOVE_ICON_PX} />
          </button>
        }
      />
    </li>
  )
}

export function QueuedTray({
  chatId,
  items,
  onEdit,
}: {
  chatId: string
  items: OutboxItem[]
  onEdit: (text: string) => void
}) {
  if (items.length === 0) return null
  const alone = items.length === 1
  return (
    <section className="tray-section" data-testid="agent-queued-tray">
      {!alone && (
        <p className="tray-head">
          <b>{items.length} queued</b>
        </p>
      )}
      <ul className="tray-list" data-flat={alone ? '' : undefined}>
        {items.map((item) => (
          <QueuedRow
            key={item.requestId}
            chatId={chatId}
            item={item}
            alone={alone}
            onEdit={onEdit}
          />
        ))}
      </ul>
    </section>
  )
}
