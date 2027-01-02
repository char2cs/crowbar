import { useCallback, useRef } from 'react'
import { isPhone } from '@/lib/shell/platform'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useTerminalStore } from '../stores/terminal-store'
import { XtermTerminal } from './terminal'
import type { TerminalFocusHandle } from './connection/terminal-focus-handle'
import { TerminalKeyBar } from './terminal-key-bar'

interface TerminalTabProps {
  sessionId: string
  bufferId: string
  paneId?: string
  workspaceId: string
  initialCommand?: string
  workingDirectory?: string
  isActive?: boolean
  isVisible?: boolean
}

function closeTerminalBuffer(sessionId: string, bufferId: string): void {
  useTerminalStore.getState().removeSession(sessionId)
  const state = windowPaneStore.getState()
  const holders = Object.values(state.panes).filter((pane) => pane.editorTabIds.includes(bufferId))
  holders.forEach((pane) => state.paneActions.removeEditorTabFromPane(pane.id, bufferId))
  state.bufferActions.closeBuffer(bufferId)
}

function activateBuffer(bufferId: string, paneId: string | undefined): void {
  const { paneActions } = windowPaneStore.getState()
  const targetPaneId = paneId ?? paneActions.getPaneByEditorTabId(bufferId)?.id
  if (!targetPaneId) return
  paneActions.activateEditorTabInPane(targetPaneId, bufferId)
  paneActions.setActivePane(targetPaneId)
}

export function TerminalTab({
  sessionId,
  bufferId,
  paneId,
  workspaceId,
  initialCommand,
  workingDirectory,
  isActive = true,
  isVisible = true,
}: TerminalTabProps) {
  const terminal = useRef<TerminalFocusHandle>(null)
  const touch = isPhone()
  const handleTerminalExit = useCallback(
    () => closeTerminalBuffer(sessionId, bufferId),
    [bufferId, sessionId],
  )
  const handleActivate = useCallback(() => activateBuffer(bufferId, paneId), [bufferId, paneId])

  return (
    <div
      className="flex h-full w-full flex-col overflow-hidden"
      onMouseDownCapture={handleActivate}
    >
      <XtermTerminal
        ref={terminal}
        sessionId={sessionId}
        workspaceId={workspaceId}
        paneId={paneId}
        isActive={isActive}
        isVisible={isVisible}
        onTerminalExit={handleTerminalExit}
        initialCommand={initialCommand}
        workingDirectory={workingDirectory}
      />
      {touch && (
        <TerminalKeyBar
          sessionId={sessionId}
          className="pb-[calc(env(safe-area-inset-bottom)+0.375rem)]"
          onSend={(bytes) => terminal.current?.send(bytes)}
        />
      )}
    </div>
  )
}
