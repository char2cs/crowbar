import { useEffect, useRef } from 'react'
import { handleCreateHomeThread } from '../action/home-actions'

export function useLaunchDraft(
  projectId: string | null | undefined,
  homeWorkspaceId: string | null,
  navigate: Parameters<typeof handleCreateHomeThread>[2],
): void {
  const opened = useRef(false)
  useEffect(() => {
    const unresolved = !projectId || !homeWorkspaceId
    if (opened.current || unresolved) return
    opened.current = true
    void handleCreateHomeThread(projectId, homeWorkspaceId, navigate)
  }, [projectId, homeWorkspaceId, navigate])
}
