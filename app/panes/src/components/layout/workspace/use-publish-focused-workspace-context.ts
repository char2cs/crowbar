import { useLayoutEffect } from 'react'
import { publishFocusedWorkspaceContext } from '@/features/window/stores/focus/focused-workspace-context-store'

interface PublishInput {
  workspaceId: string | null
  homeWorkspaceId: string | null
  projectId: string | null
  isHomeRoute: boolean
  workspacePath: string
  projectPath: string
}

export function usePublishFocusedWorkspaceContext({
  workspaceId,
  homeWorkspaceId,
  projectId,
  isHomeRoute,
  workspacePath,
  projectPath,
}: PublishInput): void {
  const isProjectHome = workspaceId ? workspaceId === homeWorkspaceId : isHomeRoute
  const rootPath = workspacePath || (isProjectHome ? projectPath : '')

  useLayoutEffect(() => {
    publishFocusedWorkspaceContext({ projectId, workspaceId, isProjectHome, rootPath })
  }, [projectId, workspaceId, isProjectHome, rootPath])
}
