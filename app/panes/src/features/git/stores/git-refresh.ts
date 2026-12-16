import { create } from 'zustand'

interface GitRefreshState {
  changed: Record<string, number>
}

/** @internal */
export const useGitRefreshStore = create<GitRefreshState>(() => ({ changed: {} }))

export function markGitStatusChanged(wsId: string): void {
  useGitRefreshStore.setState((s) => ({
    changed: { ...s.changed, [wsId]: (s.changed[wsId] ?? 0) + 1 },
  }))
}

export function onGitStatusChanged(wsId: string, listener: () => void): () => void {
  return useGitRefreshStore.subscribe((state, prev) => {
    if (state.changed[wsId] !== prev.changed[wsId]) listener()
  })
}
