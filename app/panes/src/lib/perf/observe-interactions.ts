import { perfEnabled, pushPerfEntry } from '@/lib/perf/instrumentation'

export function observeInteractions(): void {
  if (!perfEnabled()) return
  void import('web-vitals').then(({ onINP }) => {
    onINP(
      (metric) => {
        pushPerfEntry({
          name: `INP:${metric.rating}`,
          startTime: metric.entries[0]?.startTime ?? 0,
          duration: metric.value,
          entryType: 'inp',
        })
      },
      { reportAllChanges: true },
    )
  })
}
