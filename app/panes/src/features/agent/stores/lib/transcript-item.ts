import type { UserItem } from '@/features/agent/stores/lib/user-item'
import type { TextItem } from '@/features/agent/stores/lib/text-item'
import type { ToolItem } from '@/features/agent/stores/lib/tool-item'
import type { AskItem } from '@/features/agent/stores/lib/ask-item'
import type { MarkerItem } from '@/features/agent/stores/lib/marker-item'
import type { SubagentItem } from '@/features/agent/stores/lib/subagent-item'
import type { ShellItem } from '@/features/agent/stores/lib/shell-item'
import type { ReasoningItem } from '@/features/agent/stores/lib/reasoning-item'
import type { PlanSnapshotItem } from '@/features/agent/stores/lib/plan-snapshot-item'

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
