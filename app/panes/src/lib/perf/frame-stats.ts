import { useSyncExternalStore } from 'react'

export interface FrameStats {
  fps: number
  maxDt: number
  drops: number
}

const WINDOW_MS = 500
const MS_PER_SECOND = 1000
const MIN_FRAME_MS = 1
const MAX_FRAME_MS = 500
const DROP_FRAME_MS = 16
const IDLE: FrameStats = { fps: 0, maxDt: 0, drops: 0 }

class FrameSampler {
  stats = IDLE
  private rafId = 0
  private readonly listeners = new Set<() => void>()
  private prev = 0
  private windowStart = 0
  private count = 0
  private maxDt = 0
  private drops = 0

  subscribe = (listener: () => void): (() => void) => {
    this.listeners.add(listener)
    if (this.listeners.size === 1) this.start()
    return () => this.unsubscribe(listener)
  }

  getStats = () => this.stats

  private unsubscribe(listener: () => void) {
    this.listeners.delete(listener)
    if (this.listeners.size > 0) return
    cancelAnimationFrame(this.rafId)
    this.stats = IDLE
  }

  private start() {
    this.prev = performance.now()
    this.windowStart = this.prev
    this.resetWindow()
    this.rafId = requestAnimationFrame(this.tick)
  }

  private resetWindow() {
    this.count = 0
    this.maxDt = 0
    this.drops = 0
  }

  private record(dt: number) {
    if (dt <= MIN_FRAME_MS || dt >= MAX_FRAME_MS) return
    this.count++
    this.maxDt = Math.max(this.maxDt, dt)
    if (dt > DROP_FRAME_MS) this.drops++
  }

  private flush(elapsed: number, ts: number) {
    this.stats = {
      fps: Math.round((this.count / elapsed) * MS_PER_SECOND),
      maxDt: Math.round(this.maxDt),
      drops: this.drops,
    }
    this.resetWindow()
    this.windowStart = ts
    this.listeners.forEach((listener) => listener())
  }

  private tick = (ts: number) => {
    this.record(ts - this.prev)
    this.prev = ts
    const elapsed = ts - this.windowStart
    if (elapsed >= WINDOW_MS) this.flush(elapsed, ts)
    this.rafId = requestAnimationFrame(this.tick)
  }
}

const sampler = new FrameSampler()
const subscribeNothing = () => () => {}
const getIdle = () => IDLE

export function useFrameStats({ enabled }: { enabled: boolean }): FrameStats {
  return useSyncExternalStore(
    enabled ? sampler.subscribe : subscribeNothing,
    enabled ? sampler.getStats : getIdle,
  )
}
