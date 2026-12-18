import { hasLocalDaemon } from '@/features/hosts/lib/transport/local-daemon'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import type { DeviceAccess } from '@/features/hosts/types/device/device-access'
import type { PairedDevice } from '@/features/hosts/types/device/paired-device'
import type { PairingOffer } from '@/features/hosts/types/pairing/pairing-offer'
import { apiFetch } from '@/lib/api/fetch'
import type { RetryConfig } from '@/lib/api/retry-config'

export function getDeviceAccess(hostId: string, retry?: RetryConfig): Promise<DeviceAccess> {
  return apiFetch<DeviceAccess>('/v1/access', undefined, retry, hostId)
}

export function setDeviceAccess(
  hostId: string,
  change: { enabled: boolean; address?: string },
): Promise<DeviceAccess> {
  return apiFetch<DeviceAccess>(
    '/v1/access',
    {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(change),
    },
    undefined,
    hostId,
  )
}

export function mintPairingOffer(hostId: string): Promise<PairingOffer> {
  return apiFetch<PairingOffer>('/v1/pair/code', { method: 'POST' }, undefined, hostId)
}

export async function revokeDevice(hostId: string, clientId: string): Promise<void> {
  await apiFetch(
    `/v1/clients/${encodeURIComponent(clientId)}`,
    { method: 'DELETE' },
    undefined,
    hostId,
  )
}

interface ClientRow extends PairedDevice {
  revokedAt?: string
}

export async function listPairedDevices(hostId: string): Promise<PairedDevice[]> {
  const rows = await apiFetch<ClientRow[]>('/v1/clients', undefined, undefined, hostId)
  return rows
    .filter((row) => !row.revokedAt)
    .sort((a, b) => Date.parse(b.pairedAt) - Date.parse(a.pairedAt))
}

export async function localDaemonFingerprint(): Promise<string> {
  if (!hasLocalDaemon()) return ''
  try {
    return (await getDeviceAccess(LOCAL_HOST.id, { attempts: 1, baseDelayMs: 0, maxDelayMs: 0 }))
      .fingerprint
  } catch {
    return ''
  }
}
