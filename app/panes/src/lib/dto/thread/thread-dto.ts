import type { AgentAttribution } from '@/lib/dto/chat/agent-attribution'
import type { ThreadReplyDto } from '@/lib/dto/thread/thread-reply-dto'

export interface ThreadDto extends AgentAttribution {
  id: string
  projectId: string
  repoId: string
  workspaceId: string
  filePath: string
  line: number
  startLine: number
  endLine: number
  side: 'old' | 'new'
  messageId: string
  body: string
  author: string
  isAgent: boolean
  resolved: boolean
  createdAt: string
  replies: ThreadReplyDto[]
}
