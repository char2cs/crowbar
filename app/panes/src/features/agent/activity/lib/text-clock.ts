import { useCallback } from 'react'

const SECONDS_PER_MINUTE = 60
const SECONDS_PER_HOUR = 3600
const MINUTES_PER_HOUR = 60
const MS_PER_SECOND = 1000

type FormatClock = (seconds: number) => string

interface Clock {
  since: number
  format: FormatClock
}

const pad = (n: number) => String(n).padStart(2, '0')

export function formatClock(seconds: number): string {
  const safe = Math.max(0, Math.floor(seconds))
  if (safe < SECONDS_PER_MINUTE) return `${safe}s`
  const minutes = Math.floor(safe / SECONDS_PER_MINUTE)
  if (safe < SECONDS_PER_HOUR) return `${minutes}m ${pad(safe % SECONDS_PER_MINUTE)}s`
  const hours = Math.floor(safe / SECONDS_PER_HOUR)
  return `${hours}h ${pad(Math.floor((safe % SECONDS_PER_HOUR) / SECONDS_PER_MINUTE))}m`
}

export function formatTimer(seconds: number): string {
  const safe = Math.max(0, Math.floor(seconds))
  const rest = pad(safe % SECONDS_PER_MINUTE)
  const minutes = Math.floor(safe / SECONDS_PER_MINUTE)
  if (safe < SECONDS_PER_HOUR) return `${minutes}:${rest}`
  const hours = Math.floor(safe / SECONDS_PER_HOUR)
  return `${hours}:${pad(minutes % MINUTES_PER_HOUR)}:${rest}`
}

function write(el: HTMLElement, clock: Clock) {
  const elapsed = Math.max(0, Math.round((Date.now() - clock.since) / MS_PER_SECOND))
  el.textContent = clock.format(elapsed)
}

class ClockRegistry {
  private readonly clocks = new Map<HTMLElement, Clock>()
  private timer: number | null = null

  start(el: HTMLElement, since: number, format: FormatClock): () => void {
    const clock = { since, format }
    this.clocks.set(el, clock)
    write(el, clock)
    this.timer ??= window.setInterval(this.tick, MS_PER_SECOND)
    return () => this.stop(el)
  }

  private readonly tick = () => this.clocks.forEach((clock, el) => write(el, clock))

  private stop(el: HTMLElement) {
    this.clocks.delete(el)
    if (this.clocks.size > 0 || this.timer === null) return
    window.clearInterval(this.timer)
    this.timer = null
  }
}

const registry = new ClockRegistry()

export function useTextClock(since: string | undefined, format: FormatClock = formatClock) {
  return useCallback(
    (el: HTMLElement | null) => {
      const at = since ? Date.parse(since) : Number.NaN
      if (!el || Number.isNaN(at)) return undefined
      return registry.start(el, at, format)
    },
    [since, format],
  )
}
