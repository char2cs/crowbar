export interface AgentChatFolder {
  id: string
  workspaceId: string
  parentId?: string
  name: string
  kind?: 'read' | 'edit' | 'execute' | 'search' | 'fetch' | 'other' | string
  order: number
}
