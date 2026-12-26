import { useStoreWithEqualityFn } from 'zustand/traditional'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { PaneContent } from '@/features/panes/types/content/pane-content'
import { sameRenderedBuffer } from '../../lib/same-rendered-buffer'

function sameRenderedBufferList(a: PaneContent[], b: PaneContent[]): boolean {
  return a.length === b.length && a.every((buffer, i) => sameRenderedBuffer(buffer, b[i]))
}

export function useRenderedPaneBuffers(paneBufferIds: string[]): PaneContent[] {
  return useStoreWithEqualityFn(
    windowPaneStore,
    (s) => {
      const byId = new Map(s.buffers.map((b) => [b.id, b]))
      return paneBufferIds.flatMap((id) => byId.get(id) ?? [])
    },
    sameRenderedBufferList,
  )
}
