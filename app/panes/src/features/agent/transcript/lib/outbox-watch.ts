interface OutboxChange {
  newest: string | null
  sending: boolean
  working: boolean
  landed: (id: string) => boolean
}

export class OutboxWatch {
  private seen = false
  private reported: string | null = null
  private waiting: string | null = null

  pinFor(change: OutboxChange): string | null {
    const inherited = !this.seen
    this.seen = true
    if (change.newest === this.reported) return this.sent(change)
    this.reported = change.newest
    if (inherited) return null
    if (!change.newest) return this.arrived(change)
    this.waiting = `p:${change.newest}`
    return this.sent(change)
  }

  private sent(change: OutboxChange): string | null {
    const ready = change.sending && !change.working && this.waiting === `p:${change.newest}`
    return ready ? this.waiting : null
  }

  private arrived(change: OutboxChange): string | null {
    const waiting = this.waiting
    this.waiting = null
    return waiting && change.landed(waiting) ? waiting : null
  }
}
