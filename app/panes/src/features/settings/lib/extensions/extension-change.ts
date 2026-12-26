import { apiFetch } from '@/lib/api/fetch'
import type { ExtensionsRead } from '@/features/settings/lib/extensions/extensions-read'
import type { ExtensionIntent } from '@/features/window/native-chrome/screen/settings/extension-intent'

const ENABLED = 'enabled'
const CAPABILITY = 'capability'
const ACCEPT = 'accept'

export type ExtensionChange =
  | { id: string; enabled: boolean }
  | { id: string; capability: string; approved: boolean }
  | { id: string; accept: true }
  | { id: string; key: string; space?: string; value?: string | number | boolean }

type SettingChange = Extract<ExtensionChange, { key: string }>
type GrantChange = Extract<ExtensionChange, { capability: string }>

export function changeOf(intent: ExtensionIntent): ExtensionChange {
  switch (intent.type) {
    case 'setExtensionEnabled':
      return { id: intent.id, enabled: intent.enabled }
    case 'approveGrant':
      return { id: intent.extension, capability: intent.capability, approved: true }
    case 'revokeGrant':
      return { id: intent.extension, capability: intent.capability, approved: false }
    case 'acceptUpdate':
      return { id: intent.id, accept: true }
    case 'setExtensionSetting': {
      const { extension, key, space, value } = intent
      return { id: extension, key, space, value }
    }
  }
}

function patched(
  read: ExtensionsRead,
  id: string,
  patch: Partial<ExtensionsRead['records'][number]>,
): ExtensionsRead {
  const records = read.records.map((r) => (r.id === id ? { ...r, ...patch } : r))
  return { ...read, records }
}

function granted(read: ExtensionsRead, change: GrantChange): ExtensionsRead {
  const state = change.approved ? 'approved' : 'needs-approval'
  const grants = read.grants.map((g) =>
    g.extension === change.id && g.capability === change.capability
      ? { extension: g.extension, capability: g.capability, state }
      : g,
  )
  return { ...read, grants }
}

function stored(read: ExtensionsRead, { key, space, value }: SettingChange): ExtensionsRead {
  const others = read.values.filter((held) => held.key !== key || held.space !== space)
  if (value === undefined) return { ...read, values: others }
  const raw = typeof value === 'string' ? value : JSON.stringify(value)
  return { ...read, values: [...others, { key, space, value: raw }] }
}

export function applyChange(read: ExtensionsRead, change: ExtensionChange): ExtensionsRead {
  if (ENABLED in change) {
    return patched(read, change.id, { desired: change.enabled ? ENABLED : 'disabled' })
  }
  if (CAPABILITY in change) return granted(read, change)
  if (ACCEPT in change) {
    return patched(read, change.id, { staged: undefined, stagedVersion: undefined })
  }
  return stored(read, change)
}

interface Request {
  path: string
  init: RequestInit
}

function post(path: string, body?: unknown): Request {
  return { path, init: { method: 'POST', ...(body ? { body: JSON.stringify(body) } : {}) } }
}

function settingRequest({ key, space, value }: SettingChange): Request {
  const path = `/v1/settings/${encodeURIComponent(key)}`
  if (value !== undefined) {
    return { path, init: { method: 'PUT', body: JSON.stringify({ value, space }) } }
  }
  const query = space ? `?space=${encodeURIComponent(space)}` : ''
  return { path: `${path}${query}`, init: { method: 'DELETE' } }
}

function grantRequest({ id, capability, approved }: GrantChange): Request {
  if (approved) return post('/v1/permissions', { extension: id, grant: capability })
  const grant = `${encodeURIComponent(id)}:${encodeURIComponent(capability)}`
  return { path: `/v1/permissions/${grant}`, init: { method: 'DELETE' } }
}

function requestOf(change: ExtensionChange): Request {
  const extension = `/v1/extensions/${encodeURIComponent(change.id)}`
  if (ENABLED in change) return post(`${extension}/${change.enabled ? 'enable' : 'disable'}`)
  if (CAPABILITY in change) return grantRequest(change)
  if (ACCEPT in change) return post(`${extension}/accept`)
  return settingRequest(change)
}

export async function sendChange(hostId: string, change: ExtensionChange): Promise<void> {
  const { path, init } = requestOf(change)
  await apiFetch(path, init, undefined, hostId)
}
