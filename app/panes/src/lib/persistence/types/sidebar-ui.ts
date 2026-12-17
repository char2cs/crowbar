export interface SidebarUi {
  collapsedRepos?: string[]
  collapsedWorkspaces?: string[]
  collapsedProjects?: string[]
  collapsedChatRows?: string[]
  activeTab?: string
  hostFilter?: string
  lastProjectByHost?: Record<string, string>
  updatedAt: number
}
