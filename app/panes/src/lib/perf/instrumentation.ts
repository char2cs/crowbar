interface PerfLogEntry {
  name: string
  startTime: number
  duration: number
  entryType: string
}

declare global {
  interface Window {
    __CROWBAR_PERF__?: boolean
    __perfLog?: PerfLogEntry[]
    __measures?: PerfLogEntry[]
  }
}

const RING_CAP = 500
const MEASURE_RING_CAP = 2000
const MEASURE = 'measure'
const ARMED_VALUE = '1'

function armedByStorage(): boolean {
  try {
    return localStorage.getItem('crowbar:perf') === ARMED_VALUE
  } catch {
    return false
  }
}

export function perfEnabled(): boolean {
  return Boolean(import.meta.env.DEV || window.__CROWBAR_PERF__ || armedByStorage())
}

function pushRing(log: PerfLogEntry[], entry: PerfLogEntry, cap: number): void {
  log.push(entry)
  if (log.length > cap) log.shift()
}

function perfLog(): PerfLogEntry[] {
  return (window.__perfLog ??= [])
}

function measureLog(): PerfLogEntry[] {
  return (window.__measures ??= [])
}

export function pushPerfEntry(entry: PerfLogEntry): void {
  if (!perfEnabled()) return
  pushRing(perfLog(), entry, RING_CAP)
}

class PerfRecorder {
  private observer: PerformanceObserver | null = null
  private readonly openMarks = new Set<string>()

  start(name: string): void {
    this.openMarks.add(name)
    performance.mark(`${name}:start`)
  }

  end(name: string): void {
    if (!this.openMarks.delete(name)) return
    performance.mark(`${name}:end`)
    try {
      performance.measure(name, `${name}:start`, `${name}:end`)
    } catch {
      performance.clearMarks(`${name}:end`)
    }
  }

  install(): void {
    if (this.observer) return
    perfLog()
    measureLog()
    this.observer = new PerformanceObserver((list) =>
      list.getEntries().forEach((e) => this.record(e)),
    )
    try {
      this.observer.observe({ entryTypes: [MEASURE, 'event'] })
    } catch {
      this.observer.observe({ entryTypes: [MEASURE] })
    }
  }

  private record(e: PerformanceEntry): void {
    const entry = {
      name: e.name,
      startTime: e.startTime,
      duration: e.duration,
      entryType: e.entryType,
    }
    pushRing(perfLog(), entry, RING_CAP)
    if (e.entryType !== MEASURE) return
    pushRing(measureLog(), entry, MEASURE_RING_CAP)
    performance.clearMeasures(e.name)
    performance.clearMarks(`${e.name}:end`)
    if (!this.openMarks.has(e.name)) performance.clearMarks(`${e.name}:start`)
  }
}

const recorder = new PerfRecorder()

export function markStart(name: string): void {
  if (!perfEnabled()) return
  recorder.start(name)
}

export function markEnd(name: string): void {
  if (!perfEnabled()) return
  recorder.end(name)
}

export function installPerfObserver(): void {
  if (!perfEnabled()) return
  recorder.install()
}
