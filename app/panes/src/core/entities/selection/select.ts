import { useSyncExternalStore } from 'react'
import { entityStore } from '@/core/entities/entity/entity-store'
import { viewsFromEntities } from '@/core/entities/sidebar/views-from-entities'
import type { HomeTree } from '@/core/entities/sidebar/home-tree'
import type { SelectState } from '@/core/entities/selection/select-state'
import type { AgentChat } from '@/features/agent/api/chat/agent-chat'
import type { HostedSpace } from '@/core/entities/wire/space'
import type { WorkspaceDto } from '@/lib/dto/workspace/workspace-dto'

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

export function selectSpacesSynced(s: SelectState): boolean {
  return s.synced
}

export function selectSpaces(s: SelectState): HostedSpace[] {
  return s.spaces
}

export function selectAgentChat(s: SelectState, chatId: string): AgentChat | undefined {
  return s.chats[chatId]
}

export function selectRunnerChat(s: SelectState, runnerId: string): string {
  return s.byRunner[runnerId] ?? ''
}
