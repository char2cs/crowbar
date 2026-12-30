import { vi } from 'vitest'

interface ShellWindow {
  crowbar?: { post: (text: string) => void; onmessage: ((text: string) => void) | null }
}

export function hostedPage(typeId: string) {
  vi.resetModules()
  const posted: Record<string, unknown>[] = []
  const channel: NonNullable<ShellWindow['crowbar']> = {
    post: (text) => posted.push(JSON.parse(text) as Record<string, unknown>),
    onmessage: null,
  }
  ;(window as unknown as ShellWindow).crowbar = channel
  window.history.replaceState(null, '', `?t=${typeId}&g=1`)
  const deliver = (frame: object) => channel.onmessage?.(JSON.stringify(frame))
  const answer = (outcome: object) =>
    deliver({ kind: 'response', id: posted.at(-1)?.id, ...outcome })
  return { posted, deliver, answer }
}
