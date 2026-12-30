import { useStore } from 'zustand'
import { entityOf, entityStore } from '@/core/entities/entity/entity-store'
import { spaceOfKey } from '@/core/entities/operation/list/space-of-key'
import { useResolvedHost } from '@/lib/host/host-resolve'

export function useThreadPlace(threadId: string): { hostId: string; spaceId: string } {
  const spaceId = useStore(entityStore, () => spaceOfKey(threadId) ?? '')
  const hostId = useResolvedHost({ projectId: spaceId }) ?? ''
  return { hostId, spaceId }
}

export function useFolderGone(threadId: string): boolean {
  const { hostId } = useThreadPlace(threadId)
  return useStore(entityStore, (s) => {
    const folderId = entityOf(s, 'thread', hostId, threadId)?.folderId
    return !!folderId && !!entityOf(s, 'folder', hostId, folderId)?.detached
  })
}
