import { createStore } from 'zustand'
import type { ExtensionContribution } from '@/core/entities/extension/extension-contribution'
import { inOwnerOrder, type SpaceDecorations } from '@/core/entities/extension/space-decorations'

interface HostExtensions {
  listed: boolean
  contributions: readonly ExtensionContribution[]
  spaces: Readonly<Record<string, SpaceDecorations>>
}

type Hosts = Readonly<Record<string, HostExtensions>>

interface ExtensionState {
  hosts: Hosts
  keepContributions(hostId: string, contributions: readonly ExtensionContribution[]): void
  keepDecorations(hostId: string, spaceId: string, decorations: SpaceDecorations): void
  forgetSpace(hostId: string, spaceId: string): void
  forgetHost(hostId: string): void
}

const NO_HOST: HostExtensions = { listed: false, contributions: [], spaces: {} }

const ownersOf = (contributions: readonly ExtensionContribution[]) =>
  contributions.map((extension) => extension.id)

function withContributions(
  { spaces }: HostExtensions,
  contributions: readonly ExtensionContribution[],
): HostExtensions {
  const owners = ownersOf(contributions)
  const arranged = Object.entries(spaces).map(
    ([spaceId, held]) => [spaceId, inOwnerOrder(held, owners)] as const,
  )
  return { listed: true, contributions, spaces: Object.fromEntries(arranged) }
}

function withDecorations(
  { listed, contributions, spaces }: HostExtensions,
  spaceId: string,
  decorations: SpaceDecorations,
): HostExtensions {
  const arranged = inOwnerOrder(decorations, ownersOf(contributions))
  return { listed, contributions, spaces: { ...spaces, [spaceId]: arranged } }
}

function withoutKey<T>(record: Readonly<Record<string, T>>, key: string): Record<string, T> {
  const left = { ...record }
  delete left[key]
  return left
}

function withoutSpace(hosts: Hosts, hostId: string, spaceId: string): Hosts {
  const held = hosts[hostId]
  if (!held) return hosts
  return { ...hosts, [hostId]: { ...held, spaces: withoutKey(held.spaces, spaceId) } }
}

export const extensionStore = createStore<ExtensionState>()((set) => {
  const update = (hostId: string, change: (held: HostExtensions) => HostExtensions) =>
    set(({ hosts }) => ({ hosts: { ...hosts, [hostId]: change(hosts[hostId] ?? NO_HOST) } }))
  return {
    hosts: {},
    keepContributions: (hostId, contributions) =>
      update(hostId, (held) => withContributions(held, contributions)),
    keepDecorations: (hostId, spaceId, decorations) =>
      update(hostId, (held) => withDecorations(held, spaceId, decorations)),
    forgetSpace: (hostId, spaceId) =>
      set(({ hosts }) => ({ hosts: withoutSpace(hosts, hostId, spaceId) })),
    forgetHost: (hostId) => set(({ hosts }) => ({ hosts: withoutKey(hosts, hostId) })),
  }
})
