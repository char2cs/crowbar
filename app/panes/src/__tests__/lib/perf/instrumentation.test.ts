import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'

type Instrumentation = typeof import('@/lib/perf/instrumentation')

let markStart: Instrumentation['markStart']
let markEnd: Instrumentation['markEnd']
let installPerfObserver: Instrumentation['installPerfObserver']
let perfEnabled: Instrumentation['perfEnabled']
let pushPerfEntry: Instrumentation['pushPerfEntry']

const observers: PerformanceObserver[] = []

async function loadFreshInstrumentation(): Promise<void> {
  const RealObserver = PerformanceObserver
  vi.stubGlobal(
    'PerformanceObserver',
    class extends RealObserver {
      constructor(callback: PerformanceObserverCallback) {
        super(callback)
        observers.push(this)
      }
    },
  )
  vi.resetModules()
  ;({ markStart, markEnd, installPerfObserver, perfEnabled, pushPerfEntry } =
    await import('@/lib/perf/instrumentation'))
  delete window.__perfLog
  delete window.__measures
  performance.clearMarks()
  performance.clearMeasures()
}

function watchMeasures(isDone: (names: string[]) => boolean, resolve: (value: void) => void): void {
  const probe = new PerformanceObserver((list) => {
    if (isDone(list.getEntries().map((entry) => entry.name))) resolve(probe.disconnect())
  })
  probe.observe({ entryTypes: ['measure'] })
}

function observeMeasures(isDone: (names: string[]) => boolean): Promise<void> {
  return new Promise<void>((resolve) => watchMeasures(isDone, resolve))
}

function armPerf(): void {
  vi.stubGlobal('__CROWBAR_PERF__', true)
}

function disconnectObservers(): void {
  for (const observer of observers.splice(0)) observer.disconnect()
  vi.unstubAllGlobals()
}

const ARMING: Array<[string, () => void, boolean, number]> = [
  ['is disabled in prod without the arming flag', () => {}, false, 0],
  [
    "localStorage 'crowbar:perf' arms a packaged build, so a launch span is not missed",
    () => localStorage.setItem('crowbar:perf', '1'),
    true,
    1,
  ],
  ['__CROWBAR_PERF__ alone arms perf when DEV is false (packaged app)', armPerf, true, 1],
]

describe('perf instrumentation', () => {
  beforeEach(loadFreshInstrumentation)

  afterEach(() => {
    disconnectObservers()
    vi.unstubAllEnvs()
    localStorage.removeItem('crowbar:perf')
  })

  it.each(ARMING)('%s', (_name, arm, armed, measures) => {
    vi.stubEnv('DEV', false)
    arm()
    markStart('span')
    markEnd('span')
    expect(perfEnabled()).toBe(armed)
    expect(performance.getEntriesByName('span', 'measure')).toHaveLength(measures)
  })

  it('records a measure between markStart/markEnd when armed', () => {
    armPerf()
    markStart('diff.open')
    markEnd('diff.open')
    expect(performance.getEntriesByName('diff.open', 'measure')).toHaveLength(1)
  })

  it('ring buffer caps at 500 entries, dropping oldest', async () => {
    armPerf()
    installPerfObserver()
    let seen = 0
    const delivered = observeMeasures((names) => (seen += names.length) >= 510)
    for (let i = 0; i < 510; i++) performance.measure(`m${i}`)
    await delivered
    const names = window.__perfLog?.map((entry) => entry.name)
    expect(names).toHaveLength(500)
    expect(names?.[0]).toBe('m10')
    expect(names?.[499]).toBe('m509')
    expect(performance.getEntriesByType('measure')).toHaveLength(0)
  })

  it('markEnd without markStart is a safe no-op', () => {
    armPerf()
    expect(() => markEnd('never-started')).not.toThrow()
  })

  it('markEnd does not throw when the observer cleared an in-flight span start mark', async () => {
    armPerf()
    installPerfObserver()
    const drained = observeMeasures((names) => names.includes('terminal.echo'))

    markStart('terminal.echo')
    markEnd('terminal.echo')
    markStart('terminal.echo')
    await drained

    expect(() => markEnd('terminal.echo')).not.toThrow()
  })
})

describe('measure-only ring', () => {
  beforeEach(async () => {
    await loadFreshInstrumentation()
    armPerf()
  })

  afterEach(() => {
    disconnectObservers()
    vi.unstubAllEnvs()
  })

  it('mirrors measures into window.__measures separately from __perfLog', async () => {
    installPerfObserver()
    const mirrored = observeMeasures((names) => names.includes('span.a'))

    markStart('span.a')
    markEnd('span.a')
    await mirrored

    expect(window.__measures?.some((e) => e.name === 'span.a')).toBe(true)
    expect(window.__perfLog?.some((e) => e.name === 'span.a')).toBe(true)
  })

  it('keeps measures when __perfLog is flooded by non-measure entries', async () => {
    installPerfObserver()
    const mirrored = observeMeasures((names) => names.includes('span.keeper'))

    markStart('span.keeper')
    markEnd('span.keeper')
    await mirrored

    for (let i = 0; i < 1000; i++) {
      pushPerfEntry({ name: `event:${i}`, startTime: i, duration: 1, entryType: 'event' })
    }

    expect(window.__perfLog?.some((e) => e.name === 'span.keeper')).toBe(false)
    expect(window.__measures?.some((e) => e.name === 'span.keeper')).toBe(true)
  })

  it('pushPerfEntry respects the __perfLog ring cap', () => {
    installPerfObserver()
    for (let i = 0; i < 2000; i++) {
      pushPerfEntry({ name: 'INP:good', startTime: i, duration: 1, entryType: 'event' })
    }
    expect(window.__perfLog?.length).toBeLessThanOrEqual(500)
  })
})
