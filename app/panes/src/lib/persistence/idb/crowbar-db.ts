import type { DBSchema } from 'idb'
import type { ChatDto } from '@/lib/dto/chat/chat-dto'
import type { ProjectDto } from '@/lib/dto/project-dto'
import type { RepoDto } from '@/lib/dto/repo-dto'
import type { FolderDto } from '@/lib/dto/folder-dto'
import type { WorkspaceDto } from '@/lib/dto/workspace/workspace-dto'
import type { CachedFeedRecord } from '@/lib/persistence/feed/cached-feed-record'
import type { PlacementRecord } from '@/lib/persistence/layout/placement-record'
import type { EditorDraft } from '@/lib/persistence/editor-draft'
import type { SidebarUi } from '../sidebar/sidebar-ui'
import type { WorkspaceLayoutRecord } from '@/lib/persistence/layout/workspace-layout-record'

interface CachedRecord<T> {
  key: string
  data: T
  fetchedAt: number
}

export interface CrowbarDb extends DBSchema {
  'workspace-layout': {
    key: string
    value: WorkspaceLayoutRecord
  }
  'editor-drafts': { key: string; value: EditorDraft }
  'sidebar-ui': {
    key: string
    value: SidebarUi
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
    value: CachedFeedRecord
    indexes: { savedAt: number; chatId: string }
  }
  'host-placements': { key: string; value: PlacementRecord; indexes: { hostId: string } }
}
