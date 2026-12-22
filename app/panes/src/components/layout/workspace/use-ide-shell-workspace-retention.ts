import { useStore } from 'zustand'
import { selectRoots, useSelect } from '@/core/entities/selection/select'
import type { SelectState } from '@/core/entities/selection/select-state'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { selectIsFocusedPaneEmpty } from '@/features/panes/lib/view/view-selectors'
import {
  useActivePaneWorkspaceId,
  usePaneEditorWorkspaceIds,
  useViewWorkspaceIds,
} from '@/features/panes/hooks/view/use-chat-workspace-id'
import type { IdeShellWorkspaceRetention } from './ide-shell-workspace-retention'
import type { IdeShellWorkspaceRetentionInput } from './ide-shell-workspace-retention-input'
import { usePublishFocusedWorkspaceContext } from './use-publish-focused-workspace-context'

export function useIdeShellWorkspaceRetention({
  spaceId,
}: IdeShellWorkspaceRetentionInput): IdeShellWorkspaceRetention {
  const viewWorkspaceIds = useViewWorkspaceIds()
  const paneEditorWorkspaceIds = usePaneEditorWorkspaceIds()
  const effectiveActiveWorkspaceId = useActivePaneWorkspaceId() ?? spaceId
  const sidebarWorkspacePath = useSelect((s) => pathOf(s, effectiveActiveWorkspaceId))
  const projectPath = useSelect((s) => pathOf(s, spaceId))
  const isFocusedPaneEmpty = useStore(windowPaneStore, selectIsFocusedPaneEmpty)
  usePublishFocusedWorkspaceContext({
    workspaceId: isFocusedPaneEmpty ? null : effectiveActiveWorkspaceId,
    homeWorkspaceId: spaceId,
    projectId: spaceId,
    isHomeRoute: spaceId !== null,
    workspacePath: sidebarWorkspacePath,
    projectPath,
  })

  return {
    effectiveActiveWorkspaceId,
    paneWsIds: [...new Set([...viewWorkspaceIds, ...paneEditorWorkspaceIds])],
    viewWsIds: viewWorkspaceIds,
    sidebarWorkspacePath,
  }
}

function pathOf(s: SelectState, key: string | null): string {
  return key ? (selectRoots(s)[key]?.path ?? '') : ''
}
