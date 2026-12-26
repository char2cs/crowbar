import type { PlanItem } from '@/features/agent/api/row/plan-item'
import type { RowBodies } from '@/features/agent/api/row/row-bodies'
import type { ToolStatus } from '@/features/agent/stores/item/status/tool-status'

const ERROR = 'error'
const STEP_REMOVED = 'removed'

export function toolStatus(body: RowBodies['tool_call'], prev: ToolStatus | undefined): ToolStatus {
  if (body.phase === 'post') return body.status === ERROR ? ERROR : 'ok'
  if (body.phase === 'fail') {
    if (body.interrupted) return 'interrupted'
    return body.status === 'declined' ? 'declined' : ERROR
  }
  return prev ?? 'running'
}

function applyStep(items: PlanItem[], item: PlanItem): PlanItem[] {
  const at = item.id ? items.findIndex((other) => other.id === item.id) : -1
  if (item.status === STEP_REMOVED) return at >= 0 ? items.filter((_, i) => i !== at) : items
  if (at >= 0) return items.map((other, i) => (i === at ? item : other))
  return [...items, item]
}

export function upsertPlan(items: PlanItem[], next: PlanItem[]): PlanItem[] {
  return next.reduce(applyStep, [...items])
}

export const userItemId = (requestId: string | undefined, seq: number) =>
  requestId ? `p:${requestId}` : `u:${seq}`
export const textItemId = (turnId: string | undefined, messageId: string) =>
  `m:${turnId ?? ''}:${messageId}`
export const toolItemId = (toolId: string) => `t:${toolId}`
export const askItemId = (askId: string) => `a:${askId}`
export const markerItemId = (seq: number) => `k:${seq}`
export const moveItemId = (requestId: string) => `m:${requestId}`
export const shellItemId = (shellId: string) => `h:${shellId}`
export const subagentItemId = (key: string) => `s:${key}`
export const planItemId = (turnId: string) => `l:${turnId}`
export const liveKey = (stream: string, id: string) => `${stream}:${id}`
