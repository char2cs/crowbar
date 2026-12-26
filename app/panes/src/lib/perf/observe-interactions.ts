import { perfEnabled, pushPerfEntry } from '@/lib/perf/instrumentation'

type Metric = { rating: string; value: number; entries: { startTime: number }[] }

function pushInteraction(metric: Metric): void {
  pushPerfEntry({
    name: `INP:${metric.rating}`,
    startTime: metric.entries[0]?.startTime ?? 0,
    duration: metric.value,
    entryType: 'inp',
  })
}

export function observeInteractions(): void {
  if (!perfEnabled()) return
  void import('web-vitals').then(({ onINP }) => onINP(pushInteraction, { reportAllChanges: true }))
}
