interface BandViewer {
  getScrollTop(): number
  getHeight(): number
  getTopForItem(id: string): number | undefined
}

interface VisibleBand {
  first: number
  last: number
}

function lastIndexAbove(viewer: BandViewer, paths: readonly string[], y: number): number {
  const search = (low: number, high: number, best: number): number => {
    if (low > high) return best
    const mid = (low + high) >> 1
    const top = viewer.getTopForItem(paths[mid])
    if (top === undefined) return best
    return top <= y ? search(mid + 1, high, mid) : search(low, mid - 1, best)
  }
  return search(0, paths.length - 1, 0)
}

export function visibleBand(viewer: BandViewer, paths: readonly string[]): VisibleBand {
  const scrollTop = viewer.getScrollTop()
  const viewportHeight = Math.max(viewer.getHeight(), 1)
  const first = lastIndexAbove(viewer, paths, scrollTop)
  return { first, last: Math.max(first, lastIndexAbove(viewer, paths, scrollTop + viewportHeight)) }
}
