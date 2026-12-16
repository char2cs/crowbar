import type { SidebarTab } from '@/features/workspace/tree/tree-ui-store'
import type { PaneContent } from '../types/pane-content'

const FILES: SidebarTab = 'files'
const CHATS: SidebarTab = 'chats'

const SURFACE_BY_TYPE: Record<PaneContent['type'], SidebarTab> = {
  editor: FILES,
  markdownPreview: FILES,
  htmlPreview: FILES,
  branchReview: 'git',
  terminal: CHATS,
  browser: CHATS,
  newTabPage: CHATS,
}

export function sidebarSurfaceOf(type: PaneContent['type']): SidebarTab {
  return SURFACE_BY_TYPE[type]
}

export function sidebarSurfaceRoot(kind: SidebarTab) {
  return { 'data-sidebar-surface': kind, tabIndex: -1 } as const
}
