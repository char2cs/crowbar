export interface IdeShellWorkspaceRetentionInput {
  activeWorkspaceId: string | undefined
  homeWorkspaceId: string | null
  activeProjectIdFromRoute: string | undefined
  isHomeRoute: boolean
  homeWorkspacePath?: string | null
  projectPath?: string
}
