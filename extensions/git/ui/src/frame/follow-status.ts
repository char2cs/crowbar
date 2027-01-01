import { events } from '@crowbar/pane-sdk'
import { followComputer } from '@/frame/follow-computer'
import { STATUS_CHANGED_EVENT } from '@/frame/status-changed-event'

interface StatusChanged {
  folderId?: string
  threadIds?: readonly string[]
}

function names(payload: StatusChanged | null, id: string): boolean {
  return payload?.folderId === id || payload?.threadIds?.includes(id) === true
}

export function followStatus(id: string, changed: () => void): () => void {
  const stopComputer = followComputer(changed)
  const stopStatus = events.on(STATUS_CHANGED_EVENT, (payload) => {
    if (names(payload as StatusChanged | null, id)) changed()
  })
  return () => {
    stopComputer()
    stopStatus()
  }
}
