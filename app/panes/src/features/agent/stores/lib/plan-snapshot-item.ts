import type { ItemBase } from '@/features/agent/stores/lib/item-base'
import type { PlanItem } from '@/features/agent/api/plan-item'

export interface PlanSnapshotItem extends ItemBase {
  kind: 'plan'
  items: PlanItem[]
}
