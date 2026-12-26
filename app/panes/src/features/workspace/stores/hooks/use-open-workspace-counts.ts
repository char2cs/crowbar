import { useSyncExternalStore } from 'react'
import { useStore } from 'zustand'
import { entityStore, type EntityState } from '@/core/entities/entity/entity-store'
import {
  getAllActiveWorkspaceIds,
  subscribeWorkspaceRegistry,
} from '@/features/workspace/stores/registry/workspace-store-registry'

const countOpen = () => getAllActiveWorkspaceIds().length

function countWorking(s: EntityState): number {
  return Object.values(s.byKind.thread).filter((entry) => entry.data.state === 'running').length
}

export function useOpenWorkspaceCount(): number {
  return useSyncExternalStore(subscribeWorkspaceRegistry, countOpen)
}

export function useWorkingChatCount(): number {
  return useStore(entityStore, countWorking)
}
