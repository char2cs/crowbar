import type { Settings } from '@/features/settings/types/state/settings'

const SAVE_DEBOUNCE_MS = 300

export class DebouncedSettingsWriter {
  private readonly flush: (settings: Partial<Settings>) => void
  private timeout: ReturnType<typeof setTimeout> | null = null
  private pending: Partial<Settings> = {}

  constructor(flush: (settings: Partial<Settings>) => void) {
    this.flush = flush
  }

  schedule(settings: Partial<Settings>): void {
    this.pending = { ...this.pending, ...settings }
    if (this.timeout) clearTimeout(this.timeout)
    this.timeout = setTimeout(() => this.flushPending(), SAVE_DEBOUNCE_MS)
  }

  private flushPending(): void {
    const toSave = this.pending
    this.pending = {}
    this.timeout = null
    this.flush(toSave)
  }
}
