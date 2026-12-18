import { useEffect } from 'react'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { selectProjectsSynced, selectWorkspaces, useSelect } from '@/core/entities/selection/select'
import { useOperations } from '@/core/entities/operation/list/operations'
import { mergeRunsOn, shouldRedirectUnknownWorkspace } from '@/lib/store/workspace-route-guard'

export const Route = createFileRoute('/_shell/ide/$projectId/$repoId/$wsId')({
  component: WorkspaceRouteGuard,
})

function WorkspaceRouteGuard() {
  const { projectId, repoId, wsId } = Route.useParams()
  const navigate = useNavigate()
  const workspaces = useSelect(selectWorkspaces)
  const synced = useSelect(selectProjectsSynced)
  const merging = useOperations((state) => mergeRunsOn(state.ops, wsId))

  const redirect = shouldRedirectUnknownWorkspace(
    { projectId, repoId, wsId },
    { workspaceIds: Object.keys(workspaces), synced, merging },
  )

  useEffect(() => {
    if (redirect) void navigate({ to: '/', replace: true })
  }, [redirect, navigate])

  return null
}
