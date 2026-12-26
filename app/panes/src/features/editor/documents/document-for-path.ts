import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { workspaceRef, type DocumentTarget } from '@/lib/api/document/documents'
import { resolvedHostOf } from '@/lib/host/host-resolve'
import { workspaceRootPath } from '@/lib/workspace/resolve-root-path'

function relativeTo(absolutePath: string, root: string | undefined): string | null {
  if (!root) return null
  const prefix = root.endsWith('/') ? root : `${root}/`
  return absolutePath.startsWith(prefix) ? absolutePath.slice(prefix.length) || null : null
}

export function documentForPath(
  absolutePath: string,
  workspaceId: string | undefined,
): DocumentTarget | null {
  if (!workspaceId) return { absolutePath }
  const rel = relativeTo(absolutePath, workspaceRootPath(workspaceId))
  if (rel) return workspaceRef(workspaceId, rel)
  return resolvedHostOf({ wsId: workspaceId }) === LOCAL_HOST.id ? { absolutePath } : null
}
