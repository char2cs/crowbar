const hasRaf = () => typeof requestAnimationFrame === 'function'
const now = () =>
  typeof performance !== 'undefined' && typeof performance.now === 'function'
    ? performance.now()
    : Date.now()

interface RafCoalescerOptions {
  minIntervalMs?: () => number
}

export class RafCoalescer {
  private handle: number | null = null
  private usedRaf = false
  private lastRun = Number.NEGATIVE_INFINITY

  constructor(
    private readonly task: () => void,
    private readonly options: RafCoalescerOptions,
  ) {}

  readonly schedule = (): void => {
    if (this.handle !== null) return
    const minInterval = this.options.minIntervalMs?.() ?? 0
    const wait = minInterval > 0 ? minInterval - (now() - this.lastRun) : 0
    if (wait > 0) {
      this.usedRaf = false
      this.handle = setTimeout(this.run, wait) as unknown as number
      return
    }
    this.usedRaf = hasRaf()
    this.handle = this.usedRaf
      ? requestAnimationFrame(this.run)
      : (setTimeout(this.run, 0) as unknown as number)
  }

  readonly flush = (): void => {
    if (this.handle === null) return
    this.cancel()
    this.run()
  }

  readonly cancel = (): void => {
    if (this.handle === null) return
    this.release(this.handle)
    this.handle = null
  }

  private release(handle: number): void {
    if (this.usedRaf) {
      cancelAnimationFrame(handle)
      return
    }
    clearTimeout(handle as unknown as ReturnType<typeof setTimeout>)
  }

  private readonly run = (): void => {
    this.handle = null
    this.lastRun = now()
    this.task()
  }
}

export function createRafCoalescer(
  task: () => void,
  options: RafCoalescerOptions = {},
): RafCoalescer {
  return new RafCoalescer(task, options)
}
