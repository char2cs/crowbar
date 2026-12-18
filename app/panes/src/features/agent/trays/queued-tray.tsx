import { XIcon } from '@phosphor-icons/react'
import { WithTooltip } from '@/components/ui/with-tooltip'
import { PencilIcon } from '@/features/agent/shared/agent-icons'
import { discardPrompt } from '@/features/agent/stores/chat-outbox'
import type { OutboxItem } from '@/features/agent/stores/lib/outbox-item'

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
  return (
    <section className="tray-section" data-testid="agent-queued-tray">
      {items.length > 1 && (
        <p className="tray-head">
          <b>{items.length} queued</b>
        </p>
      )}
      <ul className="tray-list" data-flat={items.length === 1 ? '' : undefined}>
        {items.map((item) => (
          <li key={item.requestId}>
            {items.length === 1 && <span className="tray-label">Queued</span>}
            <span className="tray-text">{item.text}</span>
            <WithTooltip
              content="Edit"
              trigger={
                <button
                  type="button"
                  className="tray-remove"
                  aria-label="Edit queued message"
                  onClick={() => {
                    discardPrompt(chatId, item.requestId)
                    onEdit(item.text)
                  }}
                >
                  <PencilIcon size={14} />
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
                  onClick={() => discardPrompt(chatId, item.requestId)}
                >
                  <XIcon size={13} />
                </button>
              }
            />
          </li>
        ))}
      </ul>
    </section>
  )
}
