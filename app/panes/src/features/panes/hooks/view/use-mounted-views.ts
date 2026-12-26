import { startTransition, useEffect, useState } from 'react'
import { useStore } from 'zustand'
import { scheduleIdleTask } from '@/features/editor/lib/selection/idle-task'
import { pendingChatSurfaces } from '@/features/panes/stores/pending-chat-surfaces'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import type { LayoutNode } from '@/features/panes/types/layout/layout-node'
import { getAllLeafIds } from '@/features/panes/lib/layout/pane-layout'

interface ViewSlot {
  id: string
  showing: boolean
  layout: LayoutNode
}

function withIds(views: readonly ViewSlot[]) {
  return (prev: ReadonlySet<string>): ReadonlySet<string> =>
    new Set([...prev, ...views.map((v) => v.id)])
}

function recencyRank(view: ViewSlot, recentPaneIds: readonly string[]): number {
  const leaves = new Set(getAllLeafIds(view.layout))
  const rank = recentPaneIds.findIndex((id) => leaves.has(id))
  return rank === -1 ? recentPaneIds.length : rank
}

function hasNothingToWarm(view: ViewSlot, panes: Record<string, PaneGroup>): boolean {
  return getAllLeafIds(view.layout).every((id) => {
    const pane = panes[id]
    return !!pane && !pane.chatId && pane.editorTabIds.length === 0
  })
}

type SetMounted = (update: (prev: ReadonlySet<string>) => ReadonlySet<string>) => void

function mountWhenIdle(
  views: readonly ViewSlot[],
  mounted: ReadonlySet<string>,
  setMounted: SetMounted,
): (() => void) | undefined {
  const { mostRecentActivePaneIds: recent, panes } = windowPaneStore.getState()
  const next = views
    .filter((v) => !mounted.has(v.id) && !hasNothingToWarm(v, panes))
    .sort((a, b) => recencyRank(a, recent) - recencyRank(b, recent))[0]
  if (!next) return undefined
  return scheduleIdleTask(() => startTransition(() => setMounted(withIds([next])))).cancel
}

export function useMountedViews<T extends ViewSlot>(views: readonly T[]): T[] {
  const [mounted, setMounted] = useState<ReadonlySet<string>>(() => new Set())
  const surfacesPending = useStore(pendingChatSurfaces, (state) => state.pending.size > 0)

  const unmountedShowing = views.filter((v) => v.showing && !mounted.has(v.id))
  if (unmountedShowing.length > 0) setMounted(withIds(unmountedShowing))

  useEffect(() => {
    if (surfacesPending) return undefined
    return mountWhenIdle(views, mounted, setMounted)
  }, [views, mounted, surfacesPending])

  return views.filter((v) => v.showing || mounted.has(v.id))
}
