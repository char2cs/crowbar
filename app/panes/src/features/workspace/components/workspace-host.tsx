import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { selectWorkspaces, useSelect } from '@/core/entities/select'
import { markEnd, markStart } from '@/lib/perf/instrumentation'
import { getWorkspaceStore } from '../stores/workspace-store-registry'
import { WorkspaceStoreContext } from '../stores/workspace-context'
import { WorkspaceLayoutRoot } from './workspace-layout-root'
import { subscribeWorkspaceEviction } from '../lib/workspace-eviction-request'
import { WorkspaceRetainer } from '../lib/workspace-retainer'
import { activeSlotStyling, inactiveSlotStyling } from '../lib/workspace-slot-style'
import { WorkspaceView } from './workspace-view'

const EMPTY_WS_IDS: string[] = []

const ID_DELIM = '\u0000'

function idsKey(ids: readonly string[]) {
  return ids.length ? [...ids].sort().join(ID_DELIM) : ''
}

function idsOfKey(key: string) {
  return key ? key.split(ID_DELIM) : []
}

function useWorkspaceIdSets(
  homeWsIds: readonly string[],
  paneWsIds: readonly string[],
  viewWsIds: readonly string[],
) {
  const existingIdsKey = useSelect((s) => Object.keys(selectWorkspaces(s)).sort().join(ID_DELIM))
  const homeWsIdsKey = idsKey(homeWsIds)
  const paneKey = idsKey(paneWsIds)
  const viewKey = idsKey(viewWsIds)
  const existing = useMemo(
    () => new Set([...idsOfKey(existingIdsKey), ...idsOfKey(homeWsIdsKey)]),
    [existingIdsKey, homeWsIdsKey],
  )
  const viewIds = useMemo(() => new Set(idsOfKey(viewKey)), [viewKey])
  return { existing, viewIds, paneKey, viewKey }
}

function useWorkspaceSwitchSpan(activeWsId: string | null, retainer: WorkspaceRetainer) {
  const previous = useRef(activeWsId)
  useLayoutEffect(() => {
    const prev = previous.current
    previous.current = activeWsId
    if (!activeWsId || activeWsId === prev) return
    if (!retainer.isRetained(activeWsId)) return
    markStart('workspace.switch')
    const raf = requestAnimationFrame(() => markEnd('workspace.switch'))
    return () => cancelAnimationFrame(raf)
  }, [activeWsId, retainer])
}

function useDestroyEvictedStores(retainer: WorkspaceRetainer, mountedIds: readonly string[]) {
  useEffect(() => {
    retainer.destroyPending()
  }, [retainer, mountedIds])
}

interface WorkspaceHostProps {
  activeWsId: string | null
  paneWsIds?: string[]
  homeWsIds?: string[]
  viewWsIds?: string[]
}

export function WorkspaceHost({
  activeWsId,
  homeWsIds = EMPTY_WS_IDS,
  paneWsIds = EMPTY_WS_IDS,
  viewWsIds = EMPTY_WS_IDS,
}: WorkspaceHostProps) {
  const ids = useWorkspaceIdSets(homeWsIds, paneWsIds, viewWsIds)
  const [retainer] = useState(() => new WorkspaceRetainer())
  const [mountedIds, setMountedIds] = useState<string[]>(EMPTY_WS_IDS)
  retainer.observe({
    active: activeWsId,
    existing: ids.existing,
    paneIds: paneWsIds,
    viewIds: ids.viewIds,
  })

  useWorkspaceSwitchSpan(activeWsId, retainer)
  useLayoutEffect(() => {
    setMountedIds(retainer.reconcile())
  }, [retainer, activeWsId, ids.existing, ids.paneKey, ids.viewKey])
  useEffect(
    () =>
      subscribeWorkspaceEviction((wsId) => {
        if (retainer.evictRequested(wsId)) setMountedIds(retainer.reconcile())
      }),
    [retainer],
  )
  useDestroyEvictedStores(retainer, mountedIds)
  useEffect(() => () => retainer.teardown(), [retainer])

  return (
    <>
      {mountedIds.map((wsId) => (
        <WorkspaceSlot key={wsId} wsId={wsId} activeWsId={activeWsId} />
      ))}
      <WindowPaneSurface mountedIds={mountedIds} />
    </>
  )
}

function WorkspaceSlot({ wsId, activeWsId }: { wsId: string; activeWsId: string | null }) {
  const store = getWorkspaceStore(wsId)
  if (!store) return null
  const isActive = wsId === activeWsId
  const { style, inert } = isActive ? activeSlotStyling() : inactiveSlotStyling()
  return (
    <div data-workspace-slot={wsId} data-active={isActive || undefined} style={style} inert={inert}>
      <WorkspaceView wsId={wsId} store={store} active={isActive} />
    </div>
  )
}

function WindowPaneSurface({ mountedIds }: { mountedIds: readonly string[] }) {
  const ambientWsId = mountedIds[0]
  const store = ambientWsId ? getWorkspaceStore(ambientWsId) : undefined
  if (!store) return null
  return (
    <WorkspaceStoreContext.Provider value={store}>
      <WorkspaceLayoutRoot />
    </WorkspaceStoreContext.Provider>
  )
}
