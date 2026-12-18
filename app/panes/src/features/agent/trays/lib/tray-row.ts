export interface TrayRow {
  id: string
  kind: 'subagent' | 'shell' | 'monitor'
  label: string
  detail: string
  hint?: string
  status: 'running' | 'done' | 'failed' | 'stopped'
  stopping?: boolean
  shellId?: string
  startedAt: string
  endedAt?: string
}
