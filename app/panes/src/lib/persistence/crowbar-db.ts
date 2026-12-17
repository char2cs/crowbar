import type { DBSchema } from 'idb'
import type { WorkspaceLayout } from '@/features/panes/types/workspace-layout'
import type { ChatDto } from '@/lib/dto/chat-dto'
import type { ProjectDto } from '@/lib/dto/project-dto'
import type { RepoDto } from '@/lib/dto/repo-dto'
import type { FolderDto } from '@/lib/dto/folder-dto'
import type { WorkspaceDto } from '@/lib/dto/workspace-dto'
import type { CachedFeed } from '@/features/agent/stores/lib/cached-feed'
import type { PlacementRecord } from '@/lib/persistence/placement-record'
import type { EditorDraft } from '@/features/editor/documents/editor-draft'
import type { SidebarUI } from './types/sidebar-ui'

interface CachedRecord<T> {
  key: string
  data: T
  fetchedAt: number
}

export interface CrowbarDb extends DBSchema {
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
  crowbar_projects: { key: string; value: ProjectDto }
  crowbar_repos: { key: string; value: RepoDto }
  crowbar_workspaces: { key: string; value: WorkspaceDto }
  crowbar_folders: { key: string; value: FolderDto }
  crowbar_chats: { key: string; value: ChatDto }
  'chat-feeds': {
    key: [string, string]
    value: CachedFeed
    indexes: { savedAt: number; chatId: string }
  }
  'host-placements': { key: string; value: PlacementRecord; indexes: { hostId: string } }
}
