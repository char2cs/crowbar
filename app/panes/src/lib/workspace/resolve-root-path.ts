import { readSelect, selectRoots } from '@/core/entities/selection/select'

export function workspaceRootPath(wsId: string): string | undefined {
  return readSelect(selectRoots)[wsId]?.path || undefined
}
