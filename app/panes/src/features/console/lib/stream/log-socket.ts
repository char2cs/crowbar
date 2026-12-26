interface OpenHandler {
  (): void
}

interface MessageHandler {
  (event: { data: string }): void
}

interface ErrorHandler {
  (event: unknown): void
}

export interface LogSocket {
  onopen: OpenHandler | null
  onmessage: MessageHandler | null
  onclose: OpenHandler | null
  onerror: ErrorHandler | null
  close(): void
}
