import type { ReactNode } from 'react'
import { ComposerActionButton } from '@/features/agent/composer/field/composer-action-button'

interface ComposerHandleProps {
  hasText: boolean
  working: boolean
  takesMidTurn?: boolean
  canStop: boolean
  sending: boolean
  sendBlockedReason?: string
  onSend: () => void
  onStop: () => void
  attach: ReactNode
}

export function ComposerHandle({
  hasText,
  working,
  takesMidTurn,
  canStop,
  sending,
  sendBlockedReason,
  onSend,
  onStop,
  attach,
}: ComposerHandleProps) {
  return (
    <div className="handle">
      {attach}
      <ComposerActionButton
        hasText={hasText}
        working={working}
        takesMidTurn={takesMidTurn}
        canStop={canStop}
        sending={sending}
        sendBlockedReason={sendBlockedReason}
        onSend={onSend}
        onStop={onStop}
      />
    </div>
  )
}
