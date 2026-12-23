import { createStore } from 'zustand'
import type { ExtensionContribution } from '@/core/entities/extension/contribution'
import { inOwnerOrder, type SpaceDecorations } from '@/core/entities/extension/decoration'

interface HostExtensions {
  contributions: readonly ExtensionContribution[]
  spaces: Readonly<Record<string, SpaceDecorations>>
}

interface ExtensionState {
  hosts: Readonly<Record<string, HostExtensions>>
  keepContributions(hostId: string, contributions: readonly ExtensionContribution[]): void
  keepDecorations(hostId: string, spaceId: string, decorations: SpaceDecorations): void
  forgetSpace(hostId: string, spaceId: string): void
  forgetHost(hostId: string): void
}

const NO_HOST: HostExtensions = { contributions: [], spaces: {} }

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
  return { contributions, spaces: Object.fromEntries(arranged) }
}

function withDecorations(
  { contributions, spaces }: HostExtensions,
  spaceId: string,
  decorations: SpaceDecorations,
): HostExtensions {
  const arranged = inOwnerOrder(decorations, ownersOf(contributions))
  return { contributions, spaces: { ...spaces, [spaceId]: arranged } }
}

function withoutKey<T>(record: Readonly<Record<string, T>>, key: string): Record<string, T> {
  const left = { ...record }
  delete left[key]
  return left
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
      set(({ hosts }) => {
        const held = hosts[hostId]
        if (!held) return { hosts }
        const spaces = withoutKey(held.spaces, spaceId)
        return { hosts: { ...hosts, [hostId]: { ...held, spaces } } }
      }),
    forgetHost: (hostId) => set(({ hosts }) => ({ hosts: withoutKey(hosts, hostId) })),
  }
})
