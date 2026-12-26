import { createStore } from 'zustand'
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
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { presetChatLandingPresentation } from '@/features/agent/hooks/chat/use-chat-presentation'
import type { LandingChatPresentation } from '@/features/settings/lib/landing-chat-presentation'
import { runOperation } from '@/core/entities/operation/list/run-operation'
import type { OperationItem } from '@/core/entities/operation/operation-item'
import { toast } from '@/features/window/stores/notice/toast-store'
import { toastHostFailure, toastUnresolvedHost } from '@/features/hosts/lib/host-failure-notice'

const creating = createStore<{ inFlight: readonly string[] }>()(() => ({ inFlight: [] }))

const isCreating = (key: string) => creating.getState().inFlight.includes(key)

function beginCreate(key: string): void {
  creating.setState((s) => ({ inFlight: [...s.inFlight, key] }))
}

function endCreate(key: string): void {
  creating.setState((s) => ({ inFlight: s.inFlight.filter((held) => held !== key) }))
}

export interface ThreadCreate {
  inFlightKey: string
  projectId: string
  workspaceId: string
  folderId?: string
  parentThreadId?: string
  presentation?: LandingChatPresentation
  providerId?: string
  onCreated?: (chatId: string) => void | Promise<void>
}

const THREAD_LABEL = 'New thread'

const UNREACHABLE_HOST_FALLBACK = 'that host'

function threadItem(chatId: string, state: OperationItem['state']): OperationItem {
  return { id: chatId, label: THREAD_LABEL, state }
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
    folderId: spec.folderId,
    parentThreadId: spec.parentThreadId,
    surface,
  }
}

function createThreadChat(
  spec: ThreadCreate,
  provider: AgentProvider,
  chatId: string,
  surface: LandingChatPresentation | undefined,
): Promise<string> | undefined {
  let created: Promise<string> | undefined
  runOperation(
    {
      id: chatId,
      kind: 'thread.create',
      spaceId: spec.projectId,
      threadId: chatId,
      folderId: spec.folderId,
      parentThreadId: spec.parentThreadId,
      label: THREAD_LABEL,
      items: [threadItem(chatId, 'accepted')],
    },
    (opId) => {
      created = createChat(chatRequest(spec, provider, { chatId, opId }, surface))
      return created.then(() => ({ items: [threadItem(chatId, 'succeeded')] }))
    },
  )
  return created
}

export async function startThread(spec: ThreadCreate): Promise<void> {
  if (isCreating(spec.inFlightKey)) return
  beginCreate(spec.inFlightKey)
  const read = readUnreadHostProviders(spec.projectId)
  const provider = read
    ? await providerOnceHostsRead(spec, read)
    : enabledProvider(spec.projectId, spec.providerId)
  if (!provider) {
    endCreate(spec.inFlightKey)
    return
  }
  const surface = createSurfaceFor(provider, spec.presentation)
  const chatId = crypto.randomUUID()
  const ok = await createThreadChat(spec, provider, chatId, surface)?.then(
    () => true,
    () => false,
  )
  endCreate(spec.inFlightKey)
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

function readUnreadLocalProviders(): Promise<boolean> | null {
  const { status, whenLocalRead } = useAgentProvidersStore.getState()
  if (status === 'ready') return null
  return whenLocalRead().then(
    (read) => read || reportUnreachableHost(hostNameOf(LOCAL_HOST.id), undefined),
  )
}

export function readUnreadHostProviders(projectId: string): Promise<boolean> | null {
  const hostId = resolvedHostOf({ projectId })
  if (hostId === null) return null
  if (hostId === LOCAL_HOST.id) return readUnreadLocalProviders()
  if (useAgentProvidersStore.getState().remote[hostId] !== undefined) return null
  const name = hostNameOf(hostId)
  return listGlobalProviders(hostId).then(
    (providers) => adoptHostProviders(hostId, providers),
    (err: unknown) => reportUnreachableHost(name, err),
  )
}
