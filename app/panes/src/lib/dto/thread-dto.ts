interface AgentAttribution {
  providerId?: string
  chatId?: string
}

interface ThreadReplyDTO extends AgentAttribution {
  id: string
  threadId: string
  body: string
  author: string
  isAgent: boolean
  createdAt: string
}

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
  replies: ThreadReplyDTO[]
}
