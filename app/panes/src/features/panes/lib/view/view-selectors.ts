import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import type { ViewRecord } from '@/features/panes/types/view/view-record'
interface BandInput {
  views: Record<string, ViewRecord>
  viewOrder: string[]
}

class ViewSelectors {
  private readonly chatIndexCache = new WeakMap<Record<string, PaneGroup>, Map<string, string>>()
  private readonly lastIds = new Map<string, string[]>()
  private readonly bandCache = new WeakMap<
    Record<string, ViewRecord>,
    Map<string, { order: string[]; ids: string[] }>
  >()

  readonly chatPaneIndex = (panes: Record<string, PaneGroup>): Map<string, string> => {
    const cached = this.chatIndexCache.get(panes)
    if (cached) return cached
    const index = new Map<string, string>()
    for (const pane of Object.values(panes)) {
      if (pane.chatId) index.set(pane.chatId, pane.id)
    }
    this.chatIndexCache.set(panes, index)
    return index
  }

  readonly selectProjectViewIds = (state: BandInput, projectId: string): string[] => {
    const perProject = this.bandsOf(state.views)
    const hit = perProject.get(projectId)
    if (hit && hit.order === state.viewOrder) return hit.ids
    const ids = state.viewOrder.filter((id) => state.views[id]?.projectId === projectId)
    const previous = this.lastIds.get(projectId)
    const stable = previous && sameIds(previous, ids) ? previous : ids
    this.lastIds.set(projectId, stable)
    perProject.set(projectId, { order: state.viewOrder, ids: stable })
    return stable
  }

  private bandsOf(views: Record<string, ViewRecord>) {
    const known = this.bandCache.get(views)
    if (known) return known
    const fresh = new Map<string, { order: string[]; ids: string[] }>()
    this.bandCache.set(views, fresh)
    return fresh
  }
}

function createViewSelectors(): ViewSelectors {
  return new ViewSelectors()
}

export const { chatPaneIndex, selectProjectViewIds } = createViewSelectors()

function sameIds(a: readonly string[], b: readonly string[]): boolean {
  return a.length === b.length && a.every((id, i) => id === b[i])
}

export function isPaneEmpty(pane: Pick<PaneGroup, 'chatId' | 'editorTabIds'> | undefined): boolean {
  if (!pane) return false
  return pane.chatId === null && pane.editorTabIds.length === 0
}

export function selectIsFocusedPaneEmpty(state: {
  activePaneId: string
  panes: Record<string, PaneGroup>
}): boolean {
  return isPaneEmpty(state.panes[state.activePaneId])
}
