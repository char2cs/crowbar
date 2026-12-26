import { createStore } from 'zustand'

export interface HostDirectory {
  hosts(): readonly { readonly id: string }[]
  subscribe(onChange: () => void): () => void
  onRemoved(onRemoved: (hostId: string) => void): () => void
}

const bound = createStore<{ directory: HostDirectory | null }>()(() => ({ directory: null }))

export function bindHostDirectory(directory: HostDirectory): void {
  bound.setState({ directory })
}

export function hostDirectory(): HostDirectory {
  const { directory } = bound.getState()
  if (!directory) throw new Error('core is not bound: no host directory')
  return directory
}
