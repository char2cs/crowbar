import { projectDTO, putEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { putLocalOperation } from '@/core/entities/operation/list/operations'
import { forgetLocalOperation, useLocalOperationsStore } from '@/lib/store/local-operations'

export interface KnownThread {
  projectId: string
  repoId?: string
  wsId: string
  owningChatId?: string
}

export function knowThread({ projectId, repoId, wsId }: KnownThread): void {
  if (repoId === '') return putEntities('space', [projectDTO({ id: wsId })])
  const at = '2026-12-22T12:00:00Z'
  putLocalOperation({
    id: wsId,
    kind: 'thread.create',
    label: 'New thread',
    spaceId: projectId,
    threadId: wsId,
    state: 'succeeded',
    items: [],
    dismissed: false,
    createdAt: at,
    updatedAt: at,
    local: true,
  })
}

export function forgetThread(wsId: string): void {
  forgetLocalOperation(wsId)
}

export function resetKnownThreads(): void {
  useLocalOperationsStore.setState({ ops: {} })
}
