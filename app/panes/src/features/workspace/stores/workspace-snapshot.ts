import type { WorkspaceState } from './workspace-state'

export type WorkspaceSnapshot = Partial<Pick<WorkspaceState, 'recentFiles' | 'terminalLayout'>>
