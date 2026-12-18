import { useCallback, useEffect, useState } from 'react'
import { useNavigate, useRouterState } from '@tanstack/react-router'
import { useProjectStore } from '@/core/entities/selection/active-project'
import { selectProjects, useSelect } from '@/core/entities/selection/select'
import {
  recordWorkspaceScopeFromPath,
  setWorkspaceScope,
} from '@/lib/workspace/scope/workspace-scope'
import { useHomeWorkspaceState } from '@/features/workspace/lib/home-workspace-resolver'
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

function recordHomeScope(projectId: string, wsId: string, owningChatId: string | null): void {
  setWorkspaceScope({ projectId, repoId: '', wsId, owningChatId: owningChatId ?? undefined })
}

function useHomeScope(activeProjectId: string | undefined, recordFor: string | undefined) {
  const home = useHomeWorkspaceState(activeProjectId ?? null)
  if (recordFor && home.wsId) recordHomeScope(recordFor, home.wsId, home.owningChatId)
  return home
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
  const home = useHomeScope(activeProjectId, isHomeRoute ? activeProjectId : undefined)
  const allProjects = useSelect(selectProjects)
  const projectPath = allProjects.find((p) => p.id === activeProjectId)?.path ?? ''
  const retention = useIdeShellWorkspaceRetention({
    activeWorkspaceId,
    homeWorkspaceId: home.wsId,
    activeProjectIdFromRoute: activeProjectId,
    isHomeRoute,
    homeWorkspacePath: home.localPath,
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
    homeWorkspaceId: home.wsId,
    allProjects,
    ...retention,
    ...spaceCreation,
  }
}
