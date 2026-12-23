import type { Operation } from '@/core/entities/operation/operation'

export type OperationStart = Pick<
  Operation,
  'kind' | 'label' | 'spaceId' | 'folderId' | 'threadId' | 'parentThreadId'
> &
  Partial<Pick<Operation, 'id' | 'items'>>
