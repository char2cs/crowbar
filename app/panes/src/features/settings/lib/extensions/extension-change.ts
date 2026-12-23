import { apiFetch } from '@/lib/api/fetch'
import type { ExtensionsRead } from '@/features/settings/lib/extensions/extensions-read'

const ENABLED = 'enabled'

export type ExtensionChange =
  { id: string; enabled: boolean } | { id: string; capability: string; approved: boolean }

export function applyChange(read: ExtensionsRead, change: ExtensionChange): ExtensionsRead {
  if (ENABLED in change) {
    const desired = change.enabled ? ENABLED : 'disabled'
    const records = read.records.map((r) => (r.id === change.id ? { ...r, desired } : r))
    return { ...read, records }
  }
  const state = change.approved ? 'approved' : 'needs-approval'
  const grants = read.grants.map((g) =>
    g.extension === change.id && g.capability === change.capability
      ? { extension: g.extension, capability: g.capability, state }
      : g,
  )
  return { ...read, grants }
}

export async function sendChange(hostId: string, change: ExtensionChange): Promise<void> {
  const send = (path: string, init: RequestInit) => apiFetch(path, init, undefined, hostId)
  const extension = encodeURIComponent(change.id)
  if (ENABLED in change) {
    const verb = change.enabled ? 'enable' : 'disable'
    await send(`/v1/extensions/${extension}/${verb}`, { method: 'POST' })
    return
  }
  if (!change.approved) {
    const grant = encodeURIComponent(change.capability)
    await send(`/v1/permissions/${extension}:${grant}`, { method: 'DELETE' })
    return
  }
  const body = JSON.stringify({ extension: change.id, grant: change.capability })
  await send('/v1/permissions', { method: 'POST', body })
}
