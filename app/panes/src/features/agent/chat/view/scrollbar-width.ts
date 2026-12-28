const PROBE_SIZE = '100px'
const OFFSCREEN_TOP = '-9999px'
const OVERLAY_SCROLLBAR_PX = 14

export function scrollbarLane(width: number): number {
  return Math.max(width, OVERLAY_SCROLLBAR_PX)
}

function scrollingProbe(): HTMLDivElement {
  const probe = document.createElement('div')
  probe.style.position = 'absolute'
  probe.style.top = OFFSCREEN_TOP
  probe.style.width = PROBE_SIZE
  probe.style.height = PROBE_SIZE
  probe.style.overflow = 'scroll'
  return probe
}

export function watchScrollbarWidth(report: (width: number) => void): () => void {
  const probe = scrollingProbe()
  const content = document.createElement('div')
  content.style.height = PROBE_SIZE
  probe.appendChild(content)
  document.body.appendChild(probe)
  const measure = () => report(probe.offsetWidth - probe.clientWidth)
  const observer = new ResizeObserver(measure)
  observer.observe(content)
  measure()
  return () => {
    observer.disconnect()
    probe.remove()
  }
}
