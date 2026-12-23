export interface MoveBody {
  phase: 'requested' | 'done' | 'failed' | 'cancelled'
  requestId: string
  to?: string
  parentId?: string
  order?: number
  label?: string
  prepare?: string
  by?: 'user' | 'agent'
  from?: string
  fromDir?: string
  toDir?: string
  base?: string
  repo?: string
  reason?: string
}
