import type { QueuedMessage } from '@/features/agent/stores/prompt/queue/queued-message'
import { QueuedRow } from '@/features/agent/trays/queue/queued-row'

interface QueuedTrayProps {
  wsId: string
  chatId: string
  queued: QueuedMessage[]
  arriving: QueuedMessage[]
  onEdit: (message: QueuedMessage) => void
  offline?: boolean
}

export function QueuedTray(props: QueuedTrayProps) {
  const { wsId, chatId, queued, arriving, onEdit, offline } = props
  const count = queued.length + arriving.length
  if (count === 0) return null
  const label = count === 1 && <span className="tray-label">Queued</span>
  return (
    <section className="tray-section" data-testid="agent-queued-tray">
      {count > 1 && (
        <p className="tray-head">
          <b>{count} queued</b>
        </p>
      )}
      <ul className="tray-list" data-flat={count === 1 ? '' : undefined}>
        {queued.map((message) => (
          <QueuedRow
            key={message.requestId}
            wsId={wsId}
            chatId={chatId}
            message={message}
            label={label}
            onEdit={onEdit}
            offline={offline}
          />
        ))}
        {arriving.map((message) => (
          <li key={message.requestId} aria-busy>
            {label}
            <span className="tray-text">{message.text}</span>
          </li>
        ))}
      </ul>
    </section>
  )
}
