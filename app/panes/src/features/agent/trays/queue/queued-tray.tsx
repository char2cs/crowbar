import type { ReactNode } from 'react'
import { XIcon } from '@phosphor-icons/react'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { PencilIcon } from '@/features/agent/agent-icons'
import { takeOut } from '@/features/agent/stores/sending/take-back/take-back'
import type { QueuedMessage } from '@/features/agent/stores/prompt/queue/queued-message'

const EDIT_ICON_PX = 14
const REMOVE_ICON_PX = 13

interface QueuedTrayProps {
  wsId: string
  chatId: string
  queued: QueuedMessage[]
  arriving: QueuedMessage[]
  onEdit: (message: QueuedMessage) => void
}

function RowButton({
  tip,
  label,
  onClick,
  children,
}: {
  tip: string
  label: string
  onClick: () => void
  children: ReactNode
}) {
  return (
    <WithTooltip
      content={tip}
      trigger={
        <button type="button" className="tray-remove" aria-label={label} onClick={onClick}>
          {children}
        </button>
      }
    />
  )
}

export function QueuedTray({ wsId, chatId, queued, arriving, onEdit }: QueuedTrayProps) {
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
          <li key={message.requestId}>
            {label}
            <span className="tray-text">{message.text}</span>
            <RowButton tip="Edit" label="Edit queued message" onClick={() => onEdit(message)}>
              <PencilIcon size={EDIT_ICON_PX} />
            </RowButton>
            <RowButton
              tip="Remove"
              label="Remove queued message"
              onClick={() => void takeOut(wsId, chatId, message)}
            >
              <XIcon size={REMOVE_ICON_PX} />
            </RowButton>
          </li>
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
