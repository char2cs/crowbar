import type { VirtualRowExtent } from '../row/virtual-row-extent'

export interface StickyScrollLayout {
  paddingTop: number
  visibleItems: readonly VirtualRowExtent[]
}
