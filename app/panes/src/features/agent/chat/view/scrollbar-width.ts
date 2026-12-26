const PROBE_SIZE = '100px'
const OFFSCREEN_TOP = '-9999px'

export function measureScrollbarWidth(): number {
  const probe = document.createElement('div')
  probe.style.position = 'absolute'
  probe.style.top = OFFSCREEN_TOP
  probe.style.width = PROBE_SIZE
  probe.style.height = PROBE_SIZE
  probe.style.overflow = 'scroll'
  document.body.appendChild(probe)
  const width = probe.offsetWidth - probe.clientWidth
  probe.remove()
  return width
}
