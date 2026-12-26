import type { ItemBase } from '@/features/agent/stores/item/item-base'
import type { PlanItem } from '@/features/agent/api/row/plan-item'

export interface PlanSnapshotItem extends ItemBase {
  kind: 'plan'
  items: PlanItem[]
}
