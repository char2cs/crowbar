import { useSyncExternalStore } from 'react'
<<<<<<< HEAD:app/panes/src/core/entities/selection/select.ts
import { entityStore } from '@/core/entities/entity/entity-store'
import { viewsFromEntities } from '@/core/entities/sidebar/views-from-entities'
import type { HomeTree } from '@/core/entities/sidebar/home-tree'
import type { SelectState } from '@/core/entities/selection/select-state'
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import type { Project } from '@/lib/project/project'
import type { WorkspaceDto } from '@/lib/dto/workspace/workspace-dto'
=======
import { entityStore } from '@/core/entities/entity/entity-store'
import { viewsFromEntities } from '@/core/entities/sidebar/views-from-entities'
import type { HomeTree } from '@/core/entities/sidebar/home-tree'
import type { SelectState } from '@/core/entities/selection/select-state'
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import type { Project } from '@/lib/project/project'
import type { WorkspaceDto } from '@/lib/dto/workspace/workspace-dto'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/core/entities/select.ts

function selectState(): SelectState {
  return viewsFromEntities(entityStore.getState())
}

function subscribe(onChange: () => void): () => void {
  return entityStore.subscribe(onChange)
}

export function useSelect<T>(sel: (s: SelectState) => T): T {
  return useSyncExternalStore(subscribe, () => sel(selectState()))
}

export function readSelect<T>(sel: (s: SelectState) => T): T {
  return sel(selectState())
}

export function selectWorkspaces(s: SelectState): Record<string, WorkspaceDto> {
  return s.workspaces
}

export function selectHomeTrees(s: SelectState): Record<string, HomeTree> {
  return s.homeTrees
}

export function selectProjectsSynced(s: SelectState): boolean {
  return s.synced
}

export function selectProjects(s: SelectState): Project[] {
  return s.projects
}

export function selectAgentChat(s: SelectState, chatId: string): AgentChat | undefined {
  return s.chats[chatId]
}

export function selectRunnerChat(s: SelectState, runnerId: string): string {
  return s.byRunner[runnerId] ?? ''
}
