import { createChat } from '@/features/agent/api/chat/agent-chat-creates'
import {
  createSurfaceFor,
  defaultProvider,
  listGlobalProviders,
} from '@/features/agent/api/provider/agent-providers-api'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import {
  providersOf,
  useAgentProvidersStore,
} from '@/features/settings/stores/agent-providers-store'
import { hostUnavailability, resolvedHostOf } from '@/lib/host/host-resolve'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
<<<<<<< HEAD:app/panes/src/components/layout/action/thread-create.ts
import { presetChatLandingPresentation } from '@/features/agent/hooks/chat/use-chat-presentation'
import type { LandingChatPresentation } from '@/features/settings/lib/chat/landing-chat-presentation'
import { runOperation } from '@/core/entities/operation/run-operation'
import type { EntityRef } from '@/core/entities/entity/entity-ref'
import type { OperationItem } from '@/core/entities/operation/operation-item'
import { toast } from '@/features/window/stores/notice/toast-store'
import {
  toastHostFailure,
  toastUnresolvedHost,
} from '@/features/hosts/lib/failure/host-failure-notice'
=======
import { presetChatLandingPresentation } from '@/features/agent/hooks/chat/use-chat-presentation'
import type { LandingChatPresentation } from '@/features/settings/lib/chat/landing-chat-presentation'
import { runOperation } from '@/core/entities/operation/run-operation'
import type { EntityRef } from '@/core/entities/entity/entity-ref'
import type { OperationItem } from '@/core/entities/operation/operation-item'
import { toast } from '@/features/window/stores/notice/toast-store'
import { toastHostFailure, toastUnresolvedHost } from '@/features/hosts/lib/failure/host-failure-notice'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/components/layout/thread-create.ts

const createInFlight = new Set<string>()

export interface ThreadCreate {
  inFlightKey: string
  projectId: string
  workspaceId: string
  parentId: string
  presentation?: LandingChatPresentation
  providerId?: string
  onCreated?: (chatId: string) => void | Promise<void>
}

const THREAD_LABEL = 'New thread'

const UNREACHABLE_HOST_FALLBACK = 'that host'

function entityRef(kind: EntityRef['kind'], id: string): EntityRef {
  return { kind, id }
}

function threadItem(
  chatId: string,
  parentId: string,
  state: OperationItem['state'],
): OperationItem {
  return { ref: entityRef('chat', chatId), label: THREAD_LABEL, state, parentId }
}

async function providerOnceHostsRead(
  spec: ThreadCreate,
  read: Promise<boolean>,
): Promise<AgentProvider | null> {
  const hostsReady = await read
  return hostsReady ? enabledProvider(spec.projectId, spec.providerId) : null
}

function chatRequest(
  spec: ThreadCreate,
  provider: AgentProvider,
  ids: { chatId: string; opId: string },
  surface: LandingChatPresentation | undefined,
) {
  return {
    id: ids.chatId,
    opId: ids.opId,
    wsId: spec.workspaceId,
    provider: provider.id,
    parentId: spec.parentId,
    surface,
  }
}

function createThreadChat(
  spec: ThreadCreate,
  provider: AgentProvider,
  chatId: string,
  surface: LandingChatPresentation | undefined,
): Promise<string> | undefined {
  const { projectId, workspaceId, parentId } = spec
  let created: Promise<string> | undefined
  runOperation(
    {
      kind: 'chat.create',
      subject: entityRef('workspace', workspaceId),
      projectId,
      label: THREAD_LABEL,
      items: [threadItem(chatId, parentId, 'accepted')],
    },
    (opId) => {
      created = createChat(chatRequest(spec, provider, { chatId, opId }, surface))
      return created.then(() => ({ items: [threadItem(chatId, parentId, 'succeeded')] }))
    },
  )
  return created
}

export async function startThread(spec: ThreadCreate): Promise<void> {
  if (createInFlight.has(spec.inFlightKey)) return
  createInFlight.add(spec.inFlightKey)
  const read = readUnreadHostProviders(spec.projectId)
  const provider = read
    ? await providerOnceHostsRead(spec, read)
    : enabledProvider(spec.projectId, spec.providerId)
  if (!provider) {
    createInFlight.delete(spec.inFlightKey)
    return
  }
  const surface = createSurfaceFor(provider, spec.presentation)
  const chatId = crypto.randomUUID()
  const ok = await createThreadChat(spec, provider, chatId, surface)?.then(
    () => true,
    () => false,
  )
  createInFlight.delete(spec.inFlightKey)
  if (!ok) return
  if (surface) presetChatLandingPresentation(chatId, surface)
  await spec.onCreated?.(chatId)
}

function hostNameOf(hostId: string): string | undefined {
  return useHostConfigStore.getState().hosts.find((h) => h.id === hostId)?.name
}

function toastNoProvider(hostId: string): void {
  if (hostId === LOCAL_HOST.id) {
    toast.error(
      'No agent provider is enabled',
      'Enable one in Settings → Providers to start a chat or fork a workspace.',
    )
    return
  }
  const host = hostNameOf(hostId) ?? UNREACHABLE_HOST_FALLBACK
  toast.error(
    `No agent provider is enabled on ${host}`,
    `Enable one on ${host} itself: Settings → Providers sets up only this computer.`,
  )
}

export function enabledProvider(projectId: string, preferred = ''): AgentProvider | null {
  const hostId = resolvedHostOf({ projectId })
  if (hostId === null) {
    toastUnresolvedHost(hostUnavailability({ projectId }))
    return null
  }
  const provider = startingProvider(projectId, preferred)
  if (provider) return provider
  toastNoProvider(hostId)
  return null
}

export function startingProvider(projectId: string, preferred = ''): AgentProvider | undefined {
  const hostId = resolvedHostOf({ projectId })
  if (hostId === null) return undefined
  return defaultProvider(providersOf(useAgentProvidersStore.getState(), hostId), preferred)
}

function adoptHostProviders(hostId: string, providers: AgentProvider[]): boolean {
  useAgentProvidersStore.getState().setHostProviders(hostId, providers)
  return true
}

function reportUnreachableHost(name: string | undefined, err: unknown): boolean {
  if (toastHostFailure(err)) return false
  toast.error(
    `Couldn’t reach ${name ?? UNREACHABLE_HOST_FALLBACK}`,
    'Check that it is online in Settings → Hosts.',
  )
  return false
}

export function readUnreadHostProviders(projectId: string): Promise<boolean> | null {
  const hostId = resolvedHostOf({ projectId })
  if (hostId === null || hostId === LOCAL_HOST.id) return null
  if (useAgentProvidersStore.getState().remote[hostId] !== undefined) return null
  const name = hostNameOf(hostId)
  return listGlobalProviders(hostId).then(
    (providers) => adoptHostProviders(hostId, providers),
    (err: unknown) => reportUnreachableHost(name, err),
  )
}
