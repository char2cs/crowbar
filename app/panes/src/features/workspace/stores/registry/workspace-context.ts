import { createContext, useContext } from 'react'
import type { WorkspaceStore } from '../workspace-store'

export const WorkspaceStoreContext = createContext<WorkspaceStore | null>(null)

export function useWorkspaceStore(): WorkspaceStore {
  const store = useContext(WorkspaceStoreContext)
  if (!store)
    throw new Error('useWorkspaceStore must be used inside WorkspaceStoreContext.Provider')
  return store
}
