type HaltHandler = (message: string) => void

class DaemonHalt {
  private handler: HaltHandler | null = null

  listen(handler: HaltHandler): void {
    this.handler = handler
  }

  halt(message: string): void {
    this.handler?.(message)
  }
}

const daemonHalt = new DaemonHalt()

export function onDaemonHalt(handler: HaltHandler): void {
  daemonHalt.listen(handler)
}

export function haltDaemon(message: string): void {
  daemonHalt.halt(message)
}
