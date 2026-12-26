import type { DaemonEvent } from './daemon-event'

type EventOf<T extends DaemonEvent['type']> = Extract<DaemonEvent, { type: T }>

function announceExternalChange(path: string): void {
  window.dispatchEvent(
    new CustomEvent('file-external-change', { detail: { event_type: 'modify', path } }),
  )
}

export function connectDaemonEvents(): () => void {
  return window.__CROWBAR__.on<EventOf<'file:changed'>>('file:changed', (p) =>
    announceExternalChange(p.path),
  )
}
