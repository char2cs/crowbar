import { splitHostPath } from '@/lib/host/host-path'
import { wsUrl } from '@/lib/ws/socket/url'
import { inShell } from '@/lib/ws/daemon/in-shell'
import { ShellWebSocket } from '@/lib/ws/socket/shell-web-socket'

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
  const ws = new WebSocket(wsUrl(path, hostId))
  ws.binaryType = 'arraybuffer'
  return ws as unknown as TerminalSocket
}
