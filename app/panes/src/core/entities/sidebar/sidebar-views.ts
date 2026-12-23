import type { ShownRoot } from '@/core/entities/sidebar/shown-root'
import type { TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import type { HostedSpace } from '@/core/entities/wire/hosted-space'
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'

export interface SidebarViews {
  spaces: HostedSpace[]
  roots: Record<string, ShownRoot>
  trees: Record<string, TreeRow[]>
  chats: Record<string, AgentChat>
  byRunner: Record<string, string>
  synced: boolean
}
