import type { VirtualRowExtent } from './virtual-row-extent'

export interface StickyScrollLayout {
  paddingTop: number
  visibleItems: readonly VirtualRowExtent[]
}
