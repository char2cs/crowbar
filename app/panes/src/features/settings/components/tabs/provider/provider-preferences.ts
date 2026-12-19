import { arrayMove } from '@dnd-kit/sortable'
<<<<<<< HEAD:app/panes/src/features/settings/components/tabs/provider/provider-preferences.ts
import type { ProviderFlags } from '@/features/settings/components/tabs/provider/provider-flags'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { ProviderPreference } from '@/features/agent/api/provider/provider-preference'
=======
import type { ProviderFlags } from '@/features/settings/components/tabs/provider/provider-flags'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { ProviderPreference } from '@/features/agent/api/provider/provider-preference'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/settings/components/tabs/provider-preferences.ts

const NOT_FOUND = -1

function withFlags(provider: AgentProvider, flags: ProviderFlags | undefined): AgentProvider {
  return {
    ...provider,
    enabled: !(flags?.disabled ?? false),
    mcpEnabled: !(flags?.mcpDisabled ?? false),
  }
}

export function providerDisabledMap(providers: AgentProvider[]): Record<string, ProviderFlags> {
  return Object.fromEntries(
    providers.map((p) => [p.id, { disabled: !p.enabled, mcpDisabled: !p.mcpEnabled }]),
  )
}

export function buildProviderPreferences(
  orderedIds: string[],
  flagsById: Record<string, ProviderFlags>,
): ProviderPreference[] {
  return orderedIds.map((id) => ({
    id,
    disabled: flagsById[id]?.disabled ?? false,
    mcpDisabled: flagsById[id]?.mcpDisabled ?? false,
  }))
}

export function applyProviderPreferences(
  providers: AgentProvider[],
  orderedIds: string[],
  flagsById: Record<string, ProviderFlags>,
): AgentProvider[] {
  const byId = new Map(providers.map((p) => [p.id, p]))
  return orderedIds.flatMap((id) => {
    const provider = byId.get(id)
    return provider ? [withFlags(provider, flagsById[id])] : []
  })
}

export function reorderProviderIds(
  orderedIds: string[],
  activeId: string,
  overId: string,
): string[] {
  const from = orderedIds.indexOf(activeId)
  const to = orderedIds.indexOf(overId)
  const isUnmovable = from === NOT_FOUND || to === NOT_FOUND || from === to
  if (isUnmovable) return orderedIds
  return arrayMove(orderedIds, from, to)
}
