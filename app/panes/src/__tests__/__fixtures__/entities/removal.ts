import type { Operation } from '@/core/entities/operation/operation'

export const removal = (over: Partial<Operation> & { kind: string }): Operation => ({
  id: 'op',
  label: '',
  spaceId: 's1',
  state: 'accepted',
  items: [],
  dismissed: false,
  createdAt: '',
  updatedAt: '',
  local: true,
  ...over,
})
