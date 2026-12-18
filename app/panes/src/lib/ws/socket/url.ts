import { isTauri } from '@/lib/native/tauri-runtime'
import { apiBaseFor } from '@/lib/api/fetch'
import { inShell } from '@/lib/ws/daemon/in-shell'
import { LOCAL_HOST_ID } from '@/lib/ws/daemon/local-host-id'

const SOCKET_PROTOCOL: Record<string, string> = { 'https:': 'wss:', 'http:': 'ws:' }

const crowbar = (window as unknown as { __CROWBAR__?: { api?: string } }).__CROWBAR__

export function wsUrl(path: string, hostId = LOCAL_HOST_ID): string {
  if (/^wss?:\/\//i.test(path)) return path

  const base =
    hostId === LOCAL_HOST_ID
      ? crowbar?.api || import.meta.env.VITE_API_URL || window.location.origin
      : apiBaseFor(hostId)
  const resolved = new URL(path, base)
  resolved.protocol = SOCKET_PROTOCOL[resolved.protocol] ?? resolved.protocol
  return resolved.toString()
}

export function isWebSocketCapable(): boolean {
  if (isTauri() || inShell()) return true
  const base = crowbar?.api || import.meta.env.VITE_API_URL || window.location.origin
  return /^(https?|wss?):\/\//i.test(base)
}
