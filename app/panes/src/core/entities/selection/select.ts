import { useSyncExternalStore } from 'react'
import { entityStore } from '@/core/entities/entity/entity-store'
import { createViewsFromEntities } from '@/core/entities/sidebar/views-from-entities'
import type { TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import { useLocalOperationsStore } from '@/lib/store/local-operations'
import type { SelectState } from '@/core/entities/selection/select-state'
import type { AgentChat } from '@/core/entities/wire/chat/agent-chat'
import type { HostedSpace } from '@/core/entities/hosted-space'
import type { ShownRoot } from '@/core/entities/sidebar/shown-root'

const viewsFromEntities = createViewsFromEntities()

function selectState(): SelectState {
  return viewsFromEntities(entityStore.getState())
}

function subscribe(onChange: () => void): () => void {
  const stopEntities = entityStore.subscribe(onChange)
  const stopLocal = useLocalOperationsStore.subscribe(onChange)
  return () => {
    stopEntities()
    stopLocal()
  }
}

export function useSelect<T>(sel: (s: SelectState) => T): T {
  return useSyncExternalStore(subscribe, () => sel(selectState()))
}

export function readSelect<T>(sel: (s: SelectState) => T): T {
  return sel(selectState())
}

export function selectRoots(s: SelectState): Record<string, ShownRoot> {
  return s.roots
}

export function selectTrees(s: SelectState): Record<string, TreeRow[]> {
  return s.trees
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
