export type DocumentRef =
  | { authority: 'workspace'; workspaceId: string; path: string }
  | { authority: 'host'; path: string }
