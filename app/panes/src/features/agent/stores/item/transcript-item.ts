import type { UserItem } from '@/features/agent/stores/item/kind/user-item'
import type { TextItem } from '@/features/agent/stores/item/kind/text-item'
import type { ToolItem } from '@/features/agent/stores/item/work/tool-item'
import type { AskItem } from '@/features/agent/stores/item/work/ask-item'
import type { MarkerItem } from '@/features/agent/stores/item/kind/marker-item'
import type { SubagentItem } from '@/features/agent/stores/item/work/subagent-item'
import type { ShellItem } from '@/features/agent/stores/item/work/shell-item'
import type { ReasoningItem } from '@/features/agent/stores/item/kind/reasoning-item'
import type { PlanSnapshotItem } from '@/features/agent/stores/item/kind/plan-snapshot-item'

export type TranscriptItem =
  | UserItem
  | TextItem
  | ToolItem
  | AskItem
  | MarkerItem
  | SubagentItem
  | ShellItem
  | ReasoningItem
  | PlanSnapshotItem
