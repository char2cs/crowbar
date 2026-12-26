export interface TerminalFocusHandle {
  focus(): void
  send(data: string): void
}
