import { Outlet } from '@tanstack/react-router'
import { WorkspaceHost } from '@/features/workspace/components/workspace-host'
import { ErrorBoundary } from '@/components/error-boundary'
import { ViewTabsRow } from '@/features/tabs/components/bar/view-tabs-row'
import { selectSpaces, useSelect } from '@/core/entities/selection/select'
import { useShallow } from 'zustand/react/shallow'

export function IdeShellWorkspaceContent({
  effectiveActiveWorkspaceId,
  paneWsIds,
  viewWsIds,
  showViewTabs = true,
}: {
  effectiveActiveWorkspaceId: string | null
  paneWsIds: string[]
  viewWsIds: string[]
  showViewTabs?: boolean
}) {
  const spaceIds = useSelect(useShallow((s) => selectSpaces(s).map((space) => space.id)))
  return (
    <div className="relative z-[1] flex h-full min-w-0 flex-col bg-transparent">
      {showViewTabs && <ViewTabsRow />}
      <ErrorBoundary>
        <WorkspaceHost
          activeWsId={effectiveActiveWorkspaceId}
          homeWsIds={spaceIds}
          paneWsIds={paneWsIds}
          viewWsIds={viewWsIds}
        />
        <Outlet />
      </ErrorBoundary>
    </div>
  )
}
