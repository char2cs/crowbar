import { splitHostPath } from '@/lib/host/host-path'
import { wsUrl } from '@/lib/ws/socket/url'
import { TauriWebSocket } from '@/lib/ws/socket/tauri-web-socket'
import { inShell } from '@/lib/ws/daemon/in-shell'
import { ShellWebSocket } from '@/lib/ws/socket/shell-web-socket'
import { isTauri } from '@/lib/native/tauri-runtime'

const TERMINAL_READ_IDLE_TIMEOUT_MS = 90_000

export interface TerminalSocket {
  onopen: (() => void) | null
  onmessage: ((event: { data: string | ArrayBuffer }) => void) | null
  onclose: (() => void) | null
  send(data: string): void
  close(): void
}

export function openTerminalSocket(qualified: string): TerminalSocket {
  const { hostId, path } = splitHostPath(qualified)
  if (inShell()) {
    const shellSocket = new ShellWebSocket(path, hostId)
    shellSocket.binaryType = 'arraybuffer'
    return shellSocket
  }
  if (isTauri()) {
    return new TauriWebSocket(path, { idleTimeoutMs: TERMINAL_READ_IDLE_TIMEOUT_MS, hostId })
  }
  const ws = new WebSocket(wsUrl(path, hostId))
  ws.binaryType = 'arraybuffer'
  return ws as unknown as TerminalSocket
}
