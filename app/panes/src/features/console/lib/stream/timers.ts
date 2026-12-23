interface TimerCallback {
  (): void
}

export interface Timers {
  set(fn: TimerCallback, ms: number): unknown
  clear(handle: unknown): void
}
