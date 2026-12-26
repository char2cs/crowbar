import { useCallback, useEffect, useState } from 'react'
import { useNavigate, useRouterState } from '@tanstack/react-router'
import { useProjectStore } from '@/core/entities/selection/active-project'
import { selectSpaces, useSelect } from '@/core/entities/selection/select'
import { useSidebarUiStore } from '@/features/window/stores/sidebar-ui-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useIdeShellWorkspaceRetention } from './workspace/use-ide-shell-workspace-retention'
import { useRedirectIfProjectMissing } from './use-redirect-if-project-missing'

const SPACE_ROUTE = /\/ide\/([^/]+)$/

function useRouteSpace(): string | undefined {
  const pathname = useRouterState({ select: (state) => state.location.pathname })
  return pathname.match(SPACE_ROUTE)?.[1]
}

function useSpaceCreation(navigate: ReturnType<typeof useNavigate>) {
  const [creatingSpace, setCreatingSpace] = useState(false)
  const stopCreating = useCallback(() => setCreatingSpace(false), [])
  const handleSelectProject = useCallback(
    (projectId: string) => {
      setCreatingSpace(false)
      void navigate({ to: '/ide/$spaceId', params: { spaceId: projectId } })
    },
    [navigate],
  )
  const handleAddProject = useCallback(() => {
    setCreatingSpace(true)
  }, [])
  return {
    creatingSpace,
    handleCreateSpace: stopCreating,
    handleSelectProject,
    handleCancelCreateSpace: stopCreating,
    handleAddProject,
  }
}

function syncActiveProject(projectId: string): void {
  if (useProjectStore.getState().activeProjectId !== projectId) {
    useProjectStore.getState().setActiveProject(projectId)
  }
  windowPaneStore.getState().paneActions.setActiveProject(projectId)
}

export function useShellRouteState() {
  const navigate = useNavigate()
  const activeProjectId = useRouteSpace()
  const homeWorkspaceId = activeProjectId ?? null
  const allProjects = useSelect(selectSpaces)
  const retention = useIdeShellWorkspaceRetention({ spaceId: homeWorkspaceId })
  const spaceCreation = useSpaceCreation(navigate)

  useEffect(() => {
    if (activeProjectId) syncActiveProject(activeProjectId)
  }, [activeProjectId])

  const activeHostId = allProjects.find((p) => p.id === activeProjectId)?.hostId
  useEffect(() => {
    if (!activeProjectId || !activeHostId) return
    useSidebarUiStore.getState().rememberHostProject(activeHostId, activeProjectId)
  }, [activeHostId, activeProjectId])

  useRedirectIfProjectMissing(activeProjectId, navigate)

  return {
    activeProjectId,
    homeWorkspaceId,
    allProjects,
    ...retention,
    ...spaceCreation,
  }
}
