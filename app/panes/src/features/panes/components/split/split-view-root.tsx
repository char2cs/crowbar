import { useEffect, useMemo } from 'react'
import {
  useViews,
  useStageLayout,
  useActiveViewId,
  useFullscreenPaneId,
  usePaneActions,
  usePaneById,
} from '@/features/workspace/stores/hooks/use-pane-store'
import { useUIState } from '@/features/window/stores/ui/ui-state-store'
import { PaneContainer } from '../frame/pane-container'
import { PaneNodeRenderer } from './pane-node-renderer'
import { PaneBoundary } from '../frame/pane-boundary'
import { ROOT_PANE_POSITION } from '../../types/pane/pane-position'
import { getFirstLeafId } from '../../lib/layout/pane-layout'
import { useMountedViews } from '../../hooks/view/use-mounted-views'
import { useHasViewStrip } from '../../hooks/view/use-tab-view-ids'
import { CHROME_ROW_HEIGHT_PX } from '@/lib/bridge/chrome-metrics'
import type { LayoutNode } from '../../types/layout/layout-node'
import type { PaneGroup } from '../../types/pane/pane-group'

const PARKED_VIEW_STYLE: React.CSSProperties = { display: 'none' }
const SHOWING_VIEW_STYLE: React.CSSProperties = {}
const FOOTER_HEIGHT_PX = 32
const FULLSCREEN_MARGIN_PX = 8

interface ViewSlot {
  id: string
  layout: LayoutNode
  showing: boolean
}

function compareIds(a: ViewSlot, b: ViewSlot): number {
  if (a.id === b.id) return 0
  return a.id < b.id ? -1 : 1
}

function buildViewSlots(
  records: ReturnType<typeof useViews>,
  stage: LayoutNode,
  activeViewId: string | null,
): ViewSlot[] {
  const all = Object.values(records).map((view) => ({
    id: view.id,
    layout: view.layout,
    showing: view.id === activeViewId,
  }))
  all.push({ id: getFirstLeafId(stage), layout: stage, showing: activeViewId === null })
  return all.sort(compareIds)
}

function useViewSlots(): ViewSlot[] {
  const records = useViews()
  const stage = useStageLayout()
  const activeViewId = useActiveViewId()
  return useMemo(() => buildViewSlots(records, stage, activeViewId), [records, stage, activeViewId])
}

function useFullscreenPane() {
  const fullscreenPaneId = useFullscreenPaneId()
  const { exitPaneFullscreen } = usePaneActions()
  const fullscreenPane = usePaneById(fullscreenPaneId ?? '')

  useEffect(() => {
    if (fullscreenPaneId && !fullscreenPane) exitPaneFullscreen()
  }, [exitPaneFullscreen, fullscreenPane, fullscreenPaneId])

  return { fullscreenPaneId, fullscreenPane }
}

function useRootPosition() {
  const isBottomPaneVisible = useUIState((state) => state.isBottomPaneVisible)
  const hasViewStrip = useHasViewStrip()
  return useMemo(
    () => ({ ...ROOT_PANE_POSITION, atTop: !hasViewStrip, atBottom: !isBottomPaneVisible }),
    [hasViewStrip, isBottomPaneVisible],
  )
}

function FullscreenPane({ pane }: { pane: PaneGroup }) {
  const top = `${CHROME_ROW_HEIGHT_PX + FULLSCREEN_MARGIN_PX}px`
  const bottom = `${FOOTER_HEIGHT_PX + FULLSCREEN_MARGIN_PX}px`
  return (
    <div className="fixed inset-x-2 z-[10040]" style={{ top, bottom }}>
      <div className="h-full overflow-hidden rounded-xl border border-border/80 bg-transparent shadow-2xl">
        <PaneBoundary paneId={pane.id}>
          <PaneContainer pane={pane} />
        </PaneBoundary>
      </div>
    </div>
  )
}

export function SplitViewRoot() {
  const mountedViews = useMountedViews(useViewSlots())
  const { fullscreenPaneId, fullscreenPane } = useFullscreenPane()
  const rootPosition = useRootPosition()

  return (
    <>
      {mountedViews.map((view) => (
        <div
          key={view.id}
          className="h-full w-full"
          data-view-root={view.id}
          data-parked-view={view.showing ? undefined : view.id}
          style={view.showing ? SHOWING_VIEW_STYLE : PARKED_VIEW_STYLE}
          inert={!view.showing}
        >
          <PaneNodeRenderer
            node={view.layout}
            hiddenPaneId={view.showing ? fullscreenPaneId : null}
            position={rootPosition}
            showing={view.showing}
          />
        </div>
      ))}
      {fullscreenPane && <FullscreenPane pane={fullscreenPane} />}
    </>
  )
}
