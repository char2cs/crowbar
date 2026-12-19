import { useState } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/transcript/rows/move-marker.tsx
import { Button } from '@/components/ui/button/button'
import type { MoveBody } from '@/features/agent/api/folder/move-body'
import { setChatPlacement } from '@/features/agent/api/chat/agent-chat-commands'
import { useChatField } from '@/features/agent/hooks/chat/use-chat-entity'
=======
import { Button } from '@/components/ui/button/button'
import type { MoveBody } from '@/features/agent/api/folder/move-body'
import { setChatPlacement } from '@/features/agent/api/chat/agent-chat-commands'
import { useChatField } from '@/features/agent/hooks/chat/use-chat-entity'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/transcript/rows/notice/move-marker.tsx
import { report } from '@/lib/errors/report'

export function moveLabel(move: MoveBody | undefined): string {
  const where = move?.label || 'another workspace'
  switch (move?.phase) {
    case 'done':
      return move.toDir ? `Moved to ${where} — now working in ${move.toDir}` : `Moved to ${where}`
    case 'failed':
      return `Move to ${where} failed${move.reason ? `: ${move.reason}` : ''}`
    case 'cancelled':
      return 'Move cancelled'
    default:
      return `Moving to ${where} after this turn`
  }
}

async function sendAgain(
  runsIn: string,
  chatId: string,
  to: ReturnType<typeof placement>,
): Promise<void> {
  try {
    await setChatPlacement(runsIn, chatId, to)
  } catch (err) {
    report(err, { action: 'Move' })
    throw err
  }
}

function placement(move: MoveBody, workspaceId: string) {
  return {
    parentId: move.parentId ?? '',
    ...(move.order !== undefined && { order: move.order }),
    workspaceId,
    ...(move.label && { label: move.label }),
  }
}

export function MoveMarker({ chatId, move }: { chatId: string; move: MoveBody }) {
  const [sent, setSent] = useState(false)
  const runsIn = useChatField(chatId, (c) => c?.workspaceId || null)
  const waiting = useChatField(chatId, (c) => !!c?.pendingMove)
  const to = move.to
  const retryable = move.phase === 'failed' && !!to && !!runsIn && !waiting
  if (!retryable) return null
  const retry = () => {
    setSent(true)
    sendAgain(runsIn, chatId, placement(move, to)).catch(() => setSent(false))
  }
  return (
    <div className="marker-actions">
      <Button pill size="sm" variant="secondary" disabled={sent} onClick={() => retry()}>
        Retry
      </Button>
    </div>
  )
}
