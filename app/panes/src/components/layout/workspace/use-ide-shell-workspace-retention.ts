import { useEffect } from 'react'
import { useStore } from 'zustand'
import { selectWorkspaces, useSelect } from '@/core/entities/selection/select'
import type { SelectState } from '@/core/entities/selection/select-state'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { selectIsFocusedPaneEmpty } from '@/features/panes/lib/view/view-selectors'
import {
  useActivePaneWorkspaceId,
  usePaneEditorWorkspaceIds,
  useViewWorkspaceIds,
} from '@/features/panes/hooks/view/use-chat-workspace-id'
import { holdScope } from '@/core/stream/stream'
import { useResolvedHost } from '@/lib/host/host-resolve'
import type { IdeShellWorkspaceRetention } from './ide-shell-workspace-retention'
import type { IdeShellWorkspaceRetentionInput } from './ide-shell-workspace-retention-input'
import { usePublishFocusedWorkspaceContext } from './use-publish-focused-workspace-context'

interface SidebarPathInput {
  workspaceId: string | null
  homeWorkspaceId: string | null
  homeWorkspacePath: string | null
  isHomeRoute: boolean
}

function sidebarPathOf(s: SelectState, input: SidebarPathInput): string {
  const { workspaceId, homeWorkspaceId, homeWorkspacePath, isHomeRoute } = input
  if (workspaceId && workspaceId === homeWorkspaceId) return homeWorkspacePath ?? ''
  if (workspaceId) return selectWorkspaces(s)[workspaceId]?.localPath ?? ''
  return isHomeRoute ? (homeWorkspacePath ?? '') : ''
}

function effectiveWorkspaceId(
  activePaneWorkspaceId: string | null,
  input: IdeShellWorkspaceRetentionInput,
): string | null {
  const { isHomeRoute, homeWorkspaceId, activeWorkspaceId } = input
  return (
    activePaneWorkspaceId ??
    (isHomeRoute ? homeWorkspaceId : activeWorkspaceId) ??
    (isHomeRoute ? activeWorkspaceId : homeWorkspaceId) ??
    null
  )
}

function useForgeScopeHold(activeWorkspaceId: string | undefined): void {
  const forgeHost = useResolvedHost({ wsId: activeWorkspaceId ?? '' })
  useEffect(
    () =>
      activeWorkspaceId && forgeHost
        ? holdScope(forgeHost, `forge:${activeWorkspaceId}`)
        : undefined,
    [activeWorkspaceId, forgeHost],
  )
}

export function useIdeShellWorkspaceRetention(
  input: IdeShellWorkspaceRetentionInput,
): IdeShellWorkspaceRetention {
  const { activeWorkspaceId, homeWorkspaceId, activeProjectIdFromRoute, isHomeRoute } = input
  const viewWorkspaceIds = useViewWorkspaceIds()
  const paneEditorWorkspaceIds = usePaneEditorWorkspaceIds()
  const effectiveActiveWorkspaceId = effectiveWorkspaceId(useActivePaneWorkspaceId(), input)
  useForgeScopeHold(activeWorkspaceId)
  const sidebarWorkspacePath = useSelect((s) =>
    sidebarPathOf(s, {
      workspaceId: effectiveActiveWorkspaceId,
      homeWorkspaceId,
      homeWorkspacePath: input.homeWorkspacePath ?? null,
      isHomeRoute,
    }),
  )
  const isFocusedPaneEmpty = useStore(windowPaneStore, selectIsFocusedPaneEmpty)
  usePublishFocusedWorkspaceContext({
    workspaceId: isFocusedPaneEmpty ? null : effectiveActiveWorkspaceId,
    homeWorkspaceId,
    projectId: activeProjectIdFromRoute ?? null,
    isHomeRoute,
    workspacePath: sidebarWorkspacePath,
    projectPath: input.projectPath ?? '',
  })

  return {
    effectiveActiveWorkspaceId,
    paneWsIds: [...new Set([...viewWorkspaceIds, ...paneEditorWorkspaceIds])],
    viewWsIds: viewWorkspaceIds,
    sidebarWorkspacePath,
  }
}
