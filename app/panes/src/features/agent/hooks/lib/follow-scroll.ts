export interface FollowScroll {
  setTarget(target: number): void
  stop(): void
  pause(): void
}

const TAU_MS = 100
const SETTLE_PX = 0.5
const MAX_FRAME_MS = 32
const MIN_STEP_PX = 0.05

class ScrollFollower implements FollowScroll {
  private target: number | null = null
  private lastWritten: number
  private lastTime = 0
  private raf = 0
  private stopped = false

  constructor(
    private readonly el: HTMLElement,
    private readonly onTick?: (value: number) => void,
  ) {
    this.lastWritten = el.scrollTop
  }

  private snapTo(target: number) {
    this.el.scrollTop = target
    this.lastWritten = this.el.scrollTop
  }

  private step = (now: number) => {
    this.raf = 0
    const target = this.target
    if (this.stopped || target === null) return
    if (Math.abs(this.el.scrollTop - this.lastWritten) > 1) return

    const dt = Math.min(now - this.lastTime, MAX_FRAME_MS)
    this.lastTime = now
    const from = this.el.scrollTop
    const distance = target - from
    const landed = Math.abs(distance) <= SETTLE_PX
    this.el.scrollTop = landed ? target : from + distance * (1 - Math.exp(-dt / TAU_MS))
    this.lastWritten = this.el.scrollTop
    const stalled = !landed && Math.abs(this.lastWritten - from) < MIN_STEP_PX
    if (stalled) this.snapTo(target)
    this.onTick?.(this.lastWritten)
    if (!landed && !stalled) this.raf = requestAnimationFrame(this.step)
  }

  setTarget(next: number) {
    if (this.stopped) return
    this.target = next
    this.lastWritten = this.el.scrollTop
    if (this.raf !== 0) return
    this.lastTime = performance.now()
    this.raf = requestAnimationFrame(this.step)
  }

  stop() {
    this.stopped = true
    this.pause()
  }

  pause() {
    this.target = null
    if (this.raf) cancelAnimationFrame(this.raf)
    this.raf = 0
  }
}

export function createFollowScroll(
  el: HTMLElement,
  onTick?: (value: number) => void,
): FollowScroll {
  return new ScrollFollower(el, onTick)
}
