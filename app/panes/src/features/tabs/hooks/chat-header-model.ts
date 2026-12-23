import type { ChatHeaderProject } from './chat-header-project'

export const PROJECT_KIND = 'project'

export interface HeaderBranch {
  name: string
  added?: string
  deleted?: string
}

export interface ChatHeaderModel {
  branch?: HeaderBranch
  title: string | null
  working: boolean
  lead: { kind: typeof PROJECT_KIND; project: ChatHeaderProject } | null
  route: { kind: typeof PROJECT_KIND; name: string } | null
}
