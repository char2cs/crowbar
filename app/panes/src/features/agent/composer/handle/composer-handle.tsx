import type { ReactNode } from 'react'
import { ComposerActionButton } from '@/features/agent/composer/field/composer-action-button'
import { handleOffset } from '@/features/agent/composer/handle/handle-geometry'

interface ComposerHandleProps {
  fieldHeight: number
  hasText: boolean
  working: boolean
  canStop: boolean
  sending: boolean
  sendBlockedReason?: string
  onSend: () => void
  onStop: () => void
  attach: ReactNode
}

export function ComposerHandle({
  fieldHeight,
  hasText,
  working,
  canStop,
  sending,
  sendBlockedReason,
  onSend,
  onStop,
  attach,
}: ComposerHandleProps) {
  return (
    <div className="handle" style={{ transform: `translateY(${handleOffset(fieldHeight)}px)` }}>
      {attach}
      <ComposerActionButton
        hasText={hasText}
        working={working}
        canStop={canStop}
        sending={sending}
        sendBlockedReason={sendBlockedReason}
        onSend={onSend}
        onStop={onStop}
      />
    </div>
  )
}
