const inset = (px: number) => `${-Math.floor(px)}px`

function rootMarginAround(node: HTMLElement): string {
  const box = node.getBoundingClientRect()
  const { clientWidth, clientHeight } = document.documentElement
  return [
    inset(box.top),
    inset(clientWidth - box.left - box.width),
    inset(clientHeight - box.top - box.height),
    inset(box.left),
  ].join(' ')
}

function watchMoves(node: HTMLElement, onMove: () => void): IntersectionObserver {
  let first = true
  const watcher = new IntersectionObserver(
    ([entry]) => {
      const settled = first || entry.intersectionRatio === 1
      first = false
      if (!settled) onMove()
    },
    { threshold: 1, rootMargin: rootMarginAround(node) },
  )
  watcher.observe(node)
  return watcher
}

export function observeRect(node: HTMLElement, onChange: () => void): () => void {
  let layoutWatcher: IntersectionObserver | null = null

  const watchLayout = () => {
    layoutWatcher?.disconnect()
    layoutWatcher = watchMoves(node, report)
  }

  const report = () => {
    onChange()
    watchLayout()
  }

  const resizeWatcher = new ResizeObserver(report)
  resizeWatcher.observe(node)
  window.addEventListener('resize', report)
  watchLayout()

  return () => {
    resizeWatcher.disconnect()
    layoutWatcher?.disconnect()
    window.removeEventListener('resize', report)
  }
}
