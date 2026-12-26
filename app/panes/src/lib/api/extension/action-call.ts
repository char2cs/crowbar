export interface ActionCall {
  extensionId: string
  action: string
  origin: 'user' | 'page'
  spaceId: string
  folderId?: string
  threadId?: string
  values?: unknown
  operationId?: string
  consent?: string
  resumeConsent?: string
}
