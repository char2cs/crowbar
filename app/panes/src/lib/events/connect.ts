import type { DaemonEvent } from './daemon-event'

type EventOf<T extends DaemonEvent['type']> = Extract<DaemonEvent, { type: T }>

interface DaemonEventHandlers {
  onGitChanged(workspaceId: string): void
}

function announceExternalChange(path: string): void {
  window.dispatchEvent(
    new CustomEvent('file-external-change', { detail: { event_type: 'modify', path } }),
  )
}

export function connectDaemonEvents(handlers: DaemonEventHandlers): () => void {
  const unlisteners: Array<() => void> = []

  unlisteners.push(
    window.__CROWBAR__.on<EventOf<'git:changed'>>('git:changed', (p) =>
      handlers.onGitChanged(p.workspaceId),
    ),
  )

  unlisteners.push(
    window.__CROWBAR__.on<EventOf<'file:changed'>>('file:changed', (p) =>
      announceExternalChange(p.path),
    ),
  )

  return () => unlisteners.forEach((u) => u())
}
