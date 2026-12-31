import { splitHostPath } from '@/lib/host/host-path'

import { wsUrl } from './url'
import { inShell } from '../daemon/in-shell'
import { ShellWebSocket } from './shell-web-socket'
import type { WsLike } from './ws-like'

export function createTransport(endpoint: string): WsLike {
  const { hostId, path } = splitHostPath(endpoint)
  if (inShell()) return new ShellWebSocket(path, hostId)
  return new WebSocket(wsUrl(path, hostId)) as WsLike
}
