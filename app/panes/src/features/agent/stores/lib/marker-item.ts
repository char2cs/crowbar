import type { ItemBase } from '@/features/agent/stores/lib/item-base'
import type { MarkerName } from '@/features/agent/stores/lib/marker-name'
import type { MoveBody } from '@/features/agent/api/move-body'

export interface MarkerItem extends ItemBase {
  kind: 'marker'
  marker: MarkerName
  detail?: string
  reason?: string
  failureKind?: string
  chat?: string
  records?: string[]
  parts?: { marker: MarkerName; detail?: string }[]
  command?: string
  move?: MoveBody
}
