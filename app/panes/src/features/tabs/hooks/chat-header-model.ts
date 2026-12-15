export const PROJECT_KIND = 'project'

export interface ChatHeaderProject {
  id: string
  name: string
  avatarEmoji?: string
  avatarUrl?: string
}

export interface ChatHeaderModel {
  title: string | null
  working: boolean
  isThread: boolean
  lead: { kind: typeof PROJECT_KIND; project: ChatHeaderProject } | null
  route: { kind: typeof PROJECT_KIND; name: string } | null
}
