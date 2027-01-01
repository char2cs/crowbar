import type { DBSchema } from 'idb'
import type { CachedFeedRecord } from '@/lib/persistence/feed/cached-feed-record'
import type { PlacementRecord } from '@/lib/persistence/layout/placement-record'
import type { EditorDraft } from '@/lib/persistence/editor-draft'
import type { StoredDraftFile } from '@/lib/persistence/stored-draft-file'
import type { SidebarUi } from '../sidebar-ui'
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
  'draft-files': { key: string; value: StoredDraftFile[] }
  'sidebar-ui': {
    key: string
    value: SidebarUi
  }
  'workspaces-data': { key: string; value: CachedRecord<unknown> }
  'chat-history': { key: string; value: CachedRecord<unknown> }
  'projects-data': { key: string; value: CachedRecord<unknown> }
  crowbar_projects: { key: string; value: unknown }
  crowbar_repos: { key: string; value: unknown }
  crowbar_workspaces: { key: string; value: unknown }
  crowbar_folders: { key: string; value: unknown }
  crowbar_chats: { key: string; value: unknown }
  'chat-feeds': {
    key: [string, string]
    value: CachedFeedRecord
    indexes: { savedAt: number; chatId: string }
  }
  'host-placements': { key: string; value: PlacementRecord; indexes: { hostId: string } }
}
