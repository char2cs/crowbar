import { create } from 'zustand'

export interface FocusedWorkspaceContext {
  projectId: string | null
  workspaceId: string | null
  isProjectHome: boolean
  rootPath: string
}

const EMPTY_FOCUSED_WORKSPACE_CONTEXT: FocusedWorkspaceContext = {
  projectId: null,
  workspaceId: null,
  isProjectHome: false,
  rootPath: '',
}

const KEYS = Object.keys(EMPTY_FOCUSED_WORKSPACE_CONTEXT) as (keyof FocusedWorkspaceContext)[]

export const useFocusedWorkspaceContextStore = create<FocusedWorkspaceContext>(() => ({
  ...EMPTY_FOCUSED_WORKSPACE_CONTEXT,
}))

export function publishFocusedWorkspaceContext(next: FocusedWorkspaceContext): void {
  const prev = useFocusedWorkspaceContextStore.getState()
  if (KEYS.every((k) => prev[k] === next[k])) return
  useFocusedWorkspaceContextStore.setState({ ...next })
}
