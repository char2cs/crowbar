import type { ProviderToggle } from '@/features/settings/hooks/provider/provider-toggle'
import { useCallback, useEffect, useState } from 'react'
import { updateProviderPreferences } from '@/features/agent/api/provider/agent-providers-api'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import {
  applyProviderPreferences,
  buildProviderPreferences,
  providerDisabledMap,
} from '@/features/settings/components/tabs/provider/provider-preferences'
import type { ProviderFlags } from '@/features/settings/components/tabs/provider/provider-flags'
import {
  beginProviderWrite,
  isLatestProviderWrite,
  providersOf,
  useAgentProvidersStore,
} from '@/features/settings/stores/agent-providers-store'
import {
  STATUS_FAILED,
  STATUS_LOADING,
  STATUS_READY,
} from '@/features/settings/stores/types/agent-providers-status'
import type { AgentProvidersStatus } from '@/features/settings/stores/types/agent-providers-status'
import { toast } from '@/features/window/stores/notice/toast-store'

type FlagsById = Record<string, ProviderFlags>

const publish = (hostId: string, resolved: AgentProvider[]) =>
  useAgentProvidersStore.getState().setHostProviders(hostId, resolved)

function loadLocalProviders(): undefined {
  void useAgentProvidersStore.getState().loadLocal()
}

function loadRemoteProviders(
  hostId: string,
  setRemoteStatus: (status: AgentProvidersStatus) => void,
): () => void {
  let current = true
  setRemoteStatus(STATUS_LOADING)
  void useAgentProvidersStore
    .getState()
    .loadHost(hostId)
    .then((resolved) => current && setRemoteStatus(resolved ? STATUS_READY : STATUS_FAILED))
  return () => {
    current = false
  }
}

function useHostProviders(hostId: string): {
  providers: AgentProvider[]
  status: AgentProvidersStatus
  retry: () => void
} {
  const local = hostId === LOCAL_HOST.id
  const providers = useAgentProvidersStore((s) => providersOf(s, hostId))
  const localStatus = useAgentProvidersStore((s) => s.status)
  const [remoteStatus, setRemoteStatus] = useState<AgentProvidersStatus>(STATUS_LOADING)
  const [attempt, setAttempt] = useState(0)

  useEffect(
    () => (local ? loadLocalProviders() : loadRemoteProviders(hostId, setRemoteStatus)),
    [hostId, local, attempt],
  )

  const retry = useCallback(() => setAttempt((n) => n + 1), [])
  return { providers, status: local ? localStatus : remoteStatus, retry }
}

function saveProviderPreferences(hostId: string, orderedIds: string[], flagsById: FlagsById) {
  const prefs = buildProviderPreferences(orderedIds, flagsById)
  return hostId === LOCAL_HOST.id
    ? updateProviderPreferences(prefs)
    : updateProviderPreferences(prefs, hostId)
}

async function commitPreferences(hostId: string, orderedIds: string[], flagsById: FlagsById) {
  const previous = providersOf(useAgentProvidersStore.getState(), hostId)

  const seq = beginProviderWrite()
  publish(hostId, applyProviderPreferences(previous, orderedIds, flagsById))
  try {
    const resolved = await saveProviderPreferences(hostId, orderedIds, flagsById)
    if (!isLatestProviderWrite(seq)) return
    publish(hostId, resolved)
  } catch {
    if (!isLatestProviderWrite(seq)) return
    publish(hostId, previous)
    toast.error('Could not save providers', 'Crowbar could not reach the daemon — try again.')
  }
}

function flagsWith(providers: AgentProvider[], id: string, patch: Partial<ProviderFlags>) {
  const flagsById = providerDisabledMap(providers)
  const current = flagsById[id] ?? { disabled: false, mcpDisabled: false }
  return { ...flagsById, [id]: { ...current, ...patch } }
}

export function useProvidersSettings(hostId: string = LOCAL_HOST.id) {
  const { providers, status, retry } = useHostProviders(hostId)

  const toggle = useCallback(
    ({ id, enabled }: ProviderToggle) =>
      void commitPreferences(
        hostId,
        providers.map((p) => p.id),
        flagsWith(providers, id, { disabled: !enabled }),
      ),
    [hostId, providers],
  )

  const toggleTools = useCallback(
    ({ id, enabled }: ProviderToggle) =>
      void commitPreferences(
        hostId,
        providers.map((p) => p.id),
        flagsWith(providers, id, { mcpDisabled: !enabled }),
      ),
    [hostId, providers],
  )

  const reorder = useCallback(
    (orderedIds: string[]) =>
      void commitPreferences(hostId, orderedIds, providerDisabledMap(providers)),
    [hostId, providers],
  )

  return { providers, status, retry, toggle, toggleTools, reorder }
}
