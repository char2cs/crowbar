import type { PaneClient } from '@/sdk/pane/pane-client'

const HOLD_MS = 500
const MOVED_PX = 10
const CALLOUT = '-webkit-touch-callout'

class LongPress {
  private timer = 0
  private start: Touch | null = null
  private isMenuOpen = false

  begin(event: TouchEvent): void {
    this.end()
    this.isMenuOpen = false
    this.start = event.touches.length === 1 ? (event.touches[0] ?? null) : null
    if (this.start) this.timer = window.setTimeout(() => this.openMenu(), HOLD_MS)
  }

  move({ touches }: TouchEvent): void {
    const [touch] = touches
    if (!touch || !this.start) return
    const { clientX, clientY } = this.start
    const moved = Math.hypot(touch.clientX - clientX, touch.clientY - clientY)
    if (moved > MOVED_PX) this.end()
  }

  release(event: TouchEvent): void {
    this.end()
    if (this.isMenuOpen) event.preventDefault()
  }

  end(): void {
    window.clearTimeout(this.timer)
    this.start = null
  }

  private openMenu(): void {
    if (!this.start) return
    const { clientX, clientY, target } = this.start
    const press = new MouseEvent('contextmenu', {
      bubbles: true,
      cancelable: true,
      clientX,
      clientY,
    })
    this.isMenuOpen = !target.dispatchEvent(press)
  }
}

function listen(press: LongPress, signal: AbortSignal): void {
  const passive = { signal, passive: true }
  document.addEventListener('touchstart', (event) => press.begin(event), passive)
  document.addEventListener('touchmove', (event) => press.move(event), passive)
  document.addEventListener('touchcancel', () => press.end(), passive)
  document.addEventListener('touchend', (event) => press.release(event), { signal, passive: false })
}

export function followLongPress(client: Pick<PaneClient, 'onShellDraws'>): () => void {
  const root = document.documentElement
  let listening = new AbortController()
  const stop = client.onShellDraws((parts) => {
    listening.abort()
    listening = new AbortController()
    const isMenuDrawn = parts.includes('menu')
    root.style.setProperty(CALLOUT, isMenuDrawn ? 'none' : '')
    if (isMenuDrawn) listen(new LongPress(), listening.signal)
  })
  return () => {
    stop()
    listening.abort()
  }
}
