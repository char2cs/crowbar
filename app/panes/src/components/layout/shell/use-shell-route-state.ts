import { useCallback, useEffect, useState } from 'react'
import { useNavigate, useRouterState } from '@tanstack/react-router'
import { useProjectStore } from '@/core/entities/selection/active-project'
import { selectSpaces, useSelect } from '@/core/entities/selection/select'
import {
  recordWorkspaceScopeFromPath,
  setWorkspaceScope,
} from '@/lib/workspace/scope/workspace-scope'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useIdeShellWorkspaceRetention } from '../workspace/use-ide-shell-workspace-retention'
import { useRedirectIfProjectMissing } from './use-redirect-if-project-missing'

const HOME_ROUTE = /\/ide\/([^/]+)\/home$/

function useRouteIds() {
  const pathname = useRouterState({ select: (state) => state.location.pathname })
  const routeScope = recordWorkspaceScopeFromPath(pathname)
  const homeRouteMatch = routeScope ? null : pathname.match(HOME_ROUTE)
  return {
    activeProjectId: routeScope?.projectId ?? homeRouteMatch?.[1],
    activeRepoId: routeScope?.repoId,
    activeWorkspaceId: routeScope?.wsId,
    isHomeRoute: Boolean(homeRouteMatch),
  }
}

function recordHomeScope(projectId: string): void {
  setWorkspaceScope({ projectId, repoId: '', wsId: projectId })
}

function useSpaceCreation(navigate: ReturnType<typeof useNavigate>) {
  const [creatingSpace, setCreatingSpace] = useState(false)
  const stopCreating = useCallback(() => setCreatingSpace(false), [])
  const handleSelectProject = useCallback(
    (projectId: string) => {
      setCreatingSpace(false)
      void navigate({ to: '/ide/$projectId/home', params: { projectId } })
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
  const { activeProjectId, activeWorkspaceId, isHomeRoute } = useRouteIds()
  if (isHomeRoute && activeProjectId) recordHomeScope(activeProjectId)
  const homeWorkspaceId = activeProjectId ?? null
  const allProjects = useSelect(selectSpaces)
  const projectPath = allProjects.find((p) => p.id === activeProjectId)?.root ?? ''
  const retention = useIdeShellWorkspaceRetention({
    activeWorkspaceId,
    homeWorkspaceId,
    activeProjectIdFromRoute: activeProjectId,
    isHomeRoute,
    homeWorkspacePath: projectPath || null,
    projectPath,
  })
  const spaceCreation = useSpaceCreation(navigate)

  useEffect(() => {
    if (activeProjectId) syncActiveProject(activeProjectId)
  }, [activeProjectId])

  useRedirectIfProjectMissing(activeProjectId, navigate)

  return {
    activeProjectId,
    activeWorkspaceId,
    homeWorkspaceId,
    allProjects,
    ...retention,
    ...spaceCreation,
  }
}
