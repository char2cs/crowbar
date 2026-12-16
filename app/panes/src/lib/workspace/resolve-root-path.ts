import { readSelect, selectWorkspaces } from '@/core/entities/select'
import { entityOf, entityStore } from '@/core/entities/entity-store'
import { resolvedHostOf } from '@/lib/host-resolve'
import { getWorkspaceScope } from '@/lib/workspace-scope'

function projectPath(projectId: string): string | undefined {
  const hostId = resolvedHostOf({ projectId })
  return hostId ? entityOf(entityStore.getState(), 'project', hostId, projectId)?.path : undefined
}

export function workspaceRootPath(wsId: string): string | undefined {
  const held = readSelect(selectWorkspaces)[wsId]?.localPath
  if (held) return held
  const scope = getWorkspaceScope(wsId)
  return scope?.repoId === '' ? projectPath(scope.projectId) : undefined
}
