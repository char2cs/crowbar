import { CONTENT_TYPE, JSON_HEADERS } from '@/features/agent/api/json-headers'
import { getDefaultChatPresentation } from '@/features/settings/lib/chat-presentation'
import { type LandingChatPresentation } from '@/features/settings/lib/landing-chat-presentation'
import { apiFetch } from '@/lib/api/fetch'
import { hostIdForWorkspace } from '@/lib/host/host-resolve'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { ProviderPreference } from '@/features/agent/api/provider/provider-preference'
import type { PermissionLevel } from '@/core/entities/wire/chat/permission-level'
import type { DescriptorReport } from '@/features/agent/api/provider/descriptor-report'

function mapProvider(p: AgentProvider): AgentProvider {
  return {
    ...p,
    models: p.models ?? [],
    efforts: p.efforts ?? {},
    permissionLevels: p.permissionLevels ?? [],
  }
}

export async function listProviders(wsId: string): Promise<AgentProvider[]> {
  return listGlobalProviders(hostIdForWorkspace(wsId))
}

export function defaultProvider(
  providers: AgentProvider[],
  preferred = '',
): AgentProvider | undefined {
  const enabled = providers.filter((p) => p.enabled)
  const asked = enabled.find((p) => p.id === preferred)
  return asked ?? enabled.find((p) => p.connected) ?? enabled[0]
}

export function providerCanStartOnTerminal(provider: AgentProvider | undefined): boolean {
  if (!provider) return true
  return provider.hasTerminal && provider.terminalStartHere
}

export function createSurfaceFor(
  provider: AgentProvider | undefined,
  explicit?: LandingChatPresentation,
): LandingChatPresentation | undefined {
  if (explicit) return explicit
  if (!provider || !providerCanStartOnTerminal(provider)) return undefined
  return getDefaultChatPresentation() === 'terminal' ? 'terminal' : undefined
}

export async function updateProviderPreferences(
  prefs: ProviderPreference[],
  hostId?: string,
): Promise<AgentProvider[]> {
  const raw = await apiFetch<AgentProvider[]>(
    `/v1/providers`,
    {
      method: 'PUT',
      headers: JSON_HEADERS,
      body: JSON.stringify({ providers: prefs }),
    },
    undefined,
    hostId,
  )
  return (raw ?? []).map(mapProvider)
}

export async function listGlobalProviders(hostId?: string): Promise<AgentProvider[]> {
  const raw = await apiFetch<AgentProvider[]>('/v1/providers', undefined, undefined, hostId)
  return (raw ?? []).map(mapProvider)
}

export const PERMISSION_LEVEL_OPTIONS: ReadonlyArray<{
  value: PermissionLevel
  label: string
  description: string
}> = [
  { value: 'guarded', label: 'Guarded', description: 'Asks before edits, commands and tools.' },
  { value: 'trusted', label: 'Trusted', description: 'Edits files freely. Asks before commands.' },
  {
    value: 'full-auto',
    label: 'Full Auto',
    description: 'Never asks. Runs every command and tool.',
  },
]

export async function getDescriptorReports(hostId?: string): Promise<DescriptorReport[]> {
  const raw = await apiFetch<DescriptorReport[]>(
    `/v1/providers/descriptors`,
    undefined,
    undefined,
    hostId,
  )
  return (raw ?? []).map((r) => ({ ...r, findings: r.findings ?? [] }))
}

export async function uploadDescriptor(file: File): Promise<DescriptorReport> {
  const body = new Uint8Array(await file.arrayBuffer())
  return apiFetch<DescriptorReport>('/v1/providers/descriptors', {
    method: 'POST',
    headers: { [CONTENT_TYPE]: 'application/yaml' },
    body,
  })
}

export async function removeDescriptor(id: string, hostId?: string): Promise<void> {
  await apiFetch(
    `/v1/providers/descriptors/${encodeURIComponent(id)}`,
    { method: 'DELETE' },
    undefined,
    hostId,
  )
}

export async function getDefaultPermissionLevel(hostId?: string): Promise<PermissionLevel> {
  const res = await apiFetch<{ level: PermissionLevel }>(
    `/v1/providers/permission-level`,
    undefined,
    undefined,
    hostId,
  )
  return res.level
}

export async function updateDefaultPermissionLevel(
  level: PermissionLevel,
  hostId?: string,
): Promise<PermissionLevel> {
  const res = await apiFetch<{ level: PermissionLevel }>(
    `/v1/providers/permission-level`,
    {
      method: 'PUT',
      headers: JSON_HEADERS,
      body: JSON.stringify({ level }),
    },
    undefined,
    hostId,
  )
  return res.level
}
