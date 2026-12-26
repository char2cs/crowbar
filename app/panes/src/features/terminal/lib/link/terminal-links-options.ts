export interface TerminalLinksOptions {
  getRoot(): string | undefined
  openFile(absolutePath: string, line?: number): void
  onUrl(url: string, position: { x: number; y: number }): void
  onUnresolved?(candidateText: string): void
}
