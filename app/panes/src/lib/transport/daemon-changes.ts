class DaemonChangeCounter {
  private changes = 0

  note(): void {
    this.changes++
  }

  count(): number {
    return this.changes
  }
}

const counter = new DaemonChangeCounter()

export function noteDaemonChange(): void {
  counter.note()
}

export function daemonChanges(): number {
  return counter.count()
}
