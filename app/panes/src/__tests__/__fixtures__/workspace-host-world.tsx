import { createElement, useContext, useEffect, useLayoutEffect } from 'react'
import { vi } from 'vitest'
import { WorkspaceStoreContext } from '@/features/workspace/stores/workspace-context'

interface FakeStore {
  wsId: string
}

export const events: string[] = []
export const registry = new Map<string, FakeStore>()
export const ambientSeen: Array<string | undefined> = []
export const layoutMounts = { current: 0 }
export const rendering = { current: false, mintedWhileRendering: 0 }

export const hydrateSpy = vi.fn<(wsId: string) => void>()
export const destroySpy = vi.fn<(wsId: string) => void>((wsId) => {
  events.push(`destroy:${wsId}`)
  registry.delete(wsId)
})

function stopRendering() {
  rendering.current = false
}

function trackUnmount(wsId: string) {
  hydrateSpy(wsId)
  return () => void events.push(`unmount:${wsId}`)
}

function countLayoutMount() {
  layoutMounts.current++
}

export function FakeWorkspaceView({ wsId, active }: { wsId: string; active: boolean }) {
  rendering.current = true
  useLayoutEffect(stopRendering)
  useEffect(() => trackUnmount(wsId), [wsId])
  return createElement('div', { 'data-testid': `wsview-${wsId}`, 'data-active': String(active) })
}

export function FakeWorkspaceLayoutRoot() {
  const ambient = useContext(WorkspaceStoreContext) as FakeStore | null
  ambientSeen.push(ambient?.wsId)
  useEffect(countLayoutMount, [])
  return null
}

function mintStore(wsId: string) {
  if (rendering.current) rendering.mintedWhileRendering++
  if (!registry.has(wsId)) registry.set(wsId, { wsId })
  return registry.get(wsId)
}

export const fakeRegistryModule = {
  destroyWorkspaceStore: (wsId: string) => destroySpy(wsId),
  getOrCreateWorkspaceStore: mintStore,
  getWorkspaceStore: (wsId: string) => registry.get(wsId),
  setActiveWorkspaceId: () => {},
}

export function resetWorkspaceHostWorld() {
  hydrateSpy.mockClear()
  destroySpy.mockClear()
  events.length = 0
  registry.clear()
  rendering.mintedWhileRendering = 0
  layoutMounts.current = 0
  ambientSeen.length = 0
}
