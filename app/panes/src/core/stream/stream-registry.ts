import { createStore } from 'zustand'
import { HostStream } from '@/core/stream/host-stream'
import type { ScopeKindHandler } from '@/core/stream/scope/scope-kind-handler'

interface StreamRegistryState {
  handlers: Readonly<Record<string, ScopeKindHandler>>
  streams: Readonly<Record<string, HostStream>>
  stop: (() => void) | null
}

export const streamRegistry = createStore<StreamRegistryState>()(() => ({
  handlers: {},
  streams: {},
  stop: null,
}))

const scopeHandlers = () => streamRegistry.getState().handlers

export function heldStream(hostId: string): HostStream | undefined {
  return streamRegistry.getState().streams[hostId]
}

export function streamOf(hostId: string): HostStream {
  const held = heldStream(hostId)
  if (held) return held
  const stream = new HostStream(hostId, scopeHandlers)
  streamRegistry.setState((s) => ({ streams: { ...s.streams, [hostId]: stream } }))
  return stream
}

export function dropStream(hostId: string): void {
  streamRegistry.setState((s) => {
    const streams = { ...s.streams }
    delete streams[hostId]
    return { streams }
  })
}

export function addScopeKind(kind: string, handler: ScopeKindHandler): () => void {
  streamRegistry.setState((s) => ({ handlers: { ...s.handlers, [kind]: handler } }))
  return () =>
    streamRegistry.setState((s) => {
      if (s.handlers[kind] !== handler) return s
      const handlers = { ...s.handlers }
      delete handlers[kind]
      return { handlers }
    })
}
