import { useSyncExternalStore } from 'react'
import { entityStore } from '@/core/entities/entity-store'
import {
  viewsFromEntities,
  type HomeTree,
  type SidebarViews,
} from '@/core/entities/views-from-entities'
import type { AgentChat } from '@/features/agent/api/agent-chat-reads'
import type { Project } from '@/lib/dto/project-dto'
import type { WorkspaceDTO } from '@/lib/dto/workspace-dto'

export type SelectState = SidebarViews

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

export function selectWorkspaces(s: SelectState): Record<string, WorkspaceDTO> {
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
