<<<<<<< HEAD:app/panes/src/features/agent/chat/lib/offered-stop-shell.ts
import { stopShell } from '@/features/agent/api/chat/agent-chat-commands'
import { toast } from '@/features/window/stores/notice/toast-store'
import { ApiError } from '@/lib/errors/problem/api-error'
=======
import { stopShell } from '@/features/agent/api/chat/agent-chat-commands'
import { toast } from '@/features/window/stores/notice/toast-store'
import { ApiError } from '@/lib/errors/problem/api-error'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/chat/key/offered-stop-shell.ts
import { report } from '@/lib/errors/report'

function reportStopFailure(error: unknown) {
  if (error instanceof ApiError && error.problem.code === 'chat_busy') {
    toast.info('The agent is busy', 'End the shell once the current turn finishes.')
    return
  }
  report(error, { action: 'Couldn’t end the shell' })
}

export function offeredStopShell(
  wsId: string,
  chatId: string,
  availability: 'offered' | 'withheld',
) {
  if (availability === 'withheld') return undefined
  return (shellId: string) => void stopShell(wsId, chatId, shellId).catch(reportStopFailure)
}
