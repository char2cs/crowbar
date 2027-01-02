import type { ReactNode } from 'react'
import { XIcon } from '@phosphor-icons/react'
import { PencilIcon } from '@/features/agent/agent-icons'
import type { QueuedMessage } from '@/features/agent/stores/prompt/queue/queued-message'
import { removeQueued } from '@/features/agent/stores/sending/take-back/take-back'
import { TrayIconButton } from '@/features/agent/trays/row/tray-icon-button'

const EDIT_ICON_PX = 14
const REMOVE_ICON_PX = 13

interface QueuedRowProps {
  wsId: string
  chatId: string
  message: QueuedMessage
  label: ReactNode
  onEdit: (message: QueuedMessage) => void
  offline?: boolean
}

export function QueuedRow({ wsId, chatId, message, label, onEdit, offline }: QueuedRowProps) {
  return (
    <li>
      {label}
      <span className="tray-text">{message.text}</span>
      <TrayIconButton
        tip="Edit"
        label="Edit queued message"
        disabled={offline}
        onClick={() => onEdit(message)}
      >
        <PencilIcon size={EDIT_ICON_PX} />
      </TrayIconButton>
      <TrayIconButton
        tip="Remove"
        label="Remove queued message"
        disabled={offline}
        onClick={() => void removeQueued(wsId, chatId, message.requestId)}
      >
        <XIcon size={REMOVE_ICON_PX} />
      </TrayIconButton>
    </li>
  )
}
