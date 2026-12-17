import type { AgentAttribution } from '@/lib/dto/agent-attribution'

export interface ThreadReplyDto extends AgentAttribution {
  id: string
  threadId: string
  body: string
  author: string
  isAgent: boolean
  createdAt: string
}
