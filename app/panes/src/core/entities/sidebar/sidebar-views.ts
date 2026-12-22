import type { ShownRoot } from '@/core/entities/sidebar/roots'
import type { TreeRow } from '@/core/entities/sidebar/space-tree'
import type { HostedSpace } from '@/core/entities/wire/space'
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'

export interface SidebarViews {
  spaces: HostedSpace[]
  roots: Record<string, ShownRoot>
  trees: Record<string, TreeRow[]>
  chats: Record<string, AgentChat>
  byRunner: Record<string, string>
  synced: boolean
}
