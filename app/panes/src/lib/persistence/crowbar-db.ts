import type { DBSchema } from 'idb'
import type { WorkspaceLayout } from '@/features/panes/types/workspace-layout'
import type { ChatDTO } from '@/lib/dto/chat-dto'
import type { ProjectDTO } from '@/lib/dto/project-dto'
import type { RepoDTO, FolderDTO } from '@/lib/dto/repo-dto'
import type { WorkspaceDTO } from '@/lib/dto/workspace-dto'
import type { CachedFeed } from '@/features/agent/stores/lib/cached-feed'
import type { PlacementRecord } from '@/lib/persistence/placement-record'
import type { EditorDraft } from '@/features/editor/documents/draft-store'
import type { SidebarUI } from './types/sidebar-ui'

interface CachedRecord<T> {
  key: string
  data: T
  fetchedAt: number
}

export interface CrowbarDB extends DBSchema {
  'workspace-layout': {
    key: string
    value: WorkspaceLayout
  }
  'editor-drafts': { key: string; value: EditorDraft }
  'sidebar-ui': {
    key: string
    value: SidebarUI
  }
  'workspaces-data': { key: string; value: CachedRecord<unknown> }
  'chat-history': { key: string; value: CachedRecord<unknown> }
  'projects-data': { key: string; value: CachedRecord<unknown> }
  crowbar_projects: { key: string; value: ProjectDTO }
  crowbar_repos: { key: string; value: RepoDTO }
  crowbar_workspaces: { key: string; value: WorkspaceDTO }
  crowbar_folders: { key: string; value: FolderDTO }
  crowbar_chats: { key: string; value: ChatDTO }
  'chat-feeds': {
    key: [string, string]
    value: CachedFeed
    indexes: { savedAt: number; chatId: string }
  }
  'host-placements': { key: string; value: PlacementRecord; indexes: { hostId: string } }
}
