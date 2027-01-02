import { ArrowUpIcon, XIcon } from '@phosphor-icons/react'
import { PencilIcon } from '@/features/agent/agent-icons'
import type { QueuedMessage } from '@/features/agent/stores/prompt/queue/queued-message'
import { sendAgain } from '@/features/agent/stores/sending/prompt-sender'
import { removeQueued } from '@/features/agent/stores/sending/take-back/take-back'
import type { UnansweredSend } from '@/features/agent/stores/sending/unanswered/unanswered-send'
import { TrayIconButton } from '@/features/agent/trays/row/tray-icon-button'

const ICON_PX = 14

interface UnansweredRowProps {
  wsId: string
  chatId: string
  send: UnansweredSend
  onEdit: (message: QueuedMessage) => void
  offline?: boolean
}

export function UnansweredRow({ wsId, chatId, send, onEdit, offline }: UnansweredRowProps) {
  return (
    <li>
      <span className="tray-text">{send.text}</span>
      {!send.takingBack && (
        <TrayIconButton
          tip="Send again"
          label="Send message again"
          disabled={offline}
          onClick={() => sendAgain(chatId, send.requestId)}
        >
          <ArrowUpIcon size={ICON_PX} />
        </TrayIconButton>
      )}
      <TrayIconButton
        tip="Edit"
        label="Edit unanswered message"
        disabled={offline}
        onClick={() => onEdit(send)}
      >
        <PencilIcon size={ICON_PX} />
      </TrayIconButton>
      <TrayIconButton
        tip="Remove"
        label="Remove unanswered message"
        disabled={offline}
        onClick={() => void removeQueued(wsId, chatId, send.requestId)}
      >
        <XIcon size={ICON_PX} />
      </TrayIconButton>
    </li>
  )
}
