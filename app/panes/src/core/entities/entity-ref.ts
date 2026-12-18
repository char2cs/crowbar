export interface EntityRef {
  kind: 'project' | 'repo' | 'workspace' | 'chat'
  id: string
}
