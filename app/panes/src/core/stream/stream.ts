import { LOCAL_HOST_ID } from '@/lib/ws/daemon/local-host-id'
import { hostDirectory } from '@/core/stream/host-directory'
import { hostPorts } from '@/core/stream/host-ports'
import type { ScopeKindHandler } from '@/core/stream/scope/scope-kind-handler'
import type { ScopeWatch } from '@/core/stream/scope/scope-watch'
import {
  addScopeKind,
  dropStream,
  heldStream,
  streamOf,
  streamRegistry,
} from '@/core/stream/stream-registry'

export function registerScopeKind(kind: string, h: ScopeKindHandler): () => void {
  const remove = addScopeKind(kind, h)
  for (const s of Object.values(streamRegistry.getState().streams)) {
    if (s.epoch !== undefined) h.epoch?.(s.hostId, s.epoch)
  }
  return remove
}

export function holdScope(hostId: string, scope: string): () => void {
  return streamOf(hostId).hold(scope)
}

export function resubscribe(hostId: string, scope: string): void {
  heldStream(hostId)?.resubscribe(scope)
}

export function holding(hostId: string, scope: string): boolean {
  return heldStream(hostId)?.holding(scope) ?? false
}

export function watchScope(hostId: string, scope: string, watch: ScopeWatch): () => void {
  return streamOf(hostId).watch(scope, watch)
}

export function isHostListStalled(hostId: string): boolean {
  return heldStream(hostId)?.isListStalled() ?? false
}

export function onHostStreamFailure(hostId: string, listener: () => void): () => void {
  return streamOf(hostId).onFailure(listener)
}

export function onSignal<T>(
  hostId: string,
  scope: string,
  kind: string,
  cb: (data: T, id?: string) => void,
): () => void {
  return streamOf(hostId).onSignal(scope, kind, (data, id) => cb(data as T, id))
}

export function streamOpened(hostId: string): Promise<void> {
  return streamOf(hostId).opened()
}

function stopHost(hostId: string): void {
  const s = heldStream(hostId)
  if (!s) return
  s.stop()
  dropStream(hostId)
  for (const h of Object.values(streamRegistry.getState().handlers)) h.forget?.(hostId)
}

function startHostStreams(): () => void {
  const directory = hostDirectory()
  const follow = () => {
    for (const host of directory.hosts()) streamOf(host.id).start()
  }
  follow()
  const stopAdds = directory.subscribe(follow)
  const stopRemovals = directory.onRemoved(stopHost)
  return () => {
    stopAdds()
    stopRemovals()
    for (const host of directory.hosts()) heldStream(host.id)?.stop()
  }
}

export function startStream(): () => void {
  const running = streamRegistry.getState().stop
  if (running) return running
  const local = hostPorts().hasLocalDaemon() ? streamOf(LOCAL_HOST_ID) : null
  local?.start()
  const stopHosts = startHostStreams()
  const stop = () => {
    if (streamRegistry.getState().stop !== stop) return
    streamRegistry.setState({ stop: null })
    stopHosts()
    local?.stop()
  }
  streamRegistry.setState({ stop })
  return stop
}
