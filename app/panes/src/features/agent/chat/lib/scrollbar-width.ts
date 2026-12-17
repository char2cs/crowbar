const PROBE_SIZE = '100px'
const OFFSCREEN_TOP = '-9999px'

let cached: number | null = null

export function measureScrollbarWidth(): number {
  if (cached !== null) return cached
  const probe = document.createElement('div')
  probe.style.position = 'absolute'
  probe.style.top = OFFSCREEN_TOP
  probe.style.width = PROBE_SIZE
  probe.style.height = PROBE_SIZE
  probe.style.overflow = 'scroll'
  document.body.appendChild(probe)
  const width = probe.offsetWidth - probe.clientWidth
  probe.remove()
  if (width > 0) cached = width
  return width
}
