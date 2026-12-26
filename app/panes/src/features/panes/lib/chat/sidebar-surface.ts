import type { PaneContent } from '../../types/content/pane-content'

type SidebarTab = 'chats' | 'files'

const FILES: SidebarTab = 'files'
const CHATS: SidebarTab = 'chats'

const SURFACE_BY_TYPE: Record<PaneContent['type'], SidebarTab> = {
  editor: FILES,
  markdownPreview: FILES,
  htmlPreview: FILES,
  terminal: CHATS,
  browser: CHATS,
  newTabPage: CHATS,
  extensionPage: CHATS,
}

export function sidebarSurfaceOf(type: PaneContent['type']): SidebarTab {
  return SURFACE_BY_TYPE[type]
}

export function sidebarSurfaceRoot(kind: SidebarTab) {
  return { 'data-sidebar-surface': kind, tabIndex: -1 } as const
}
