export interface EdgeScrollHandlers {
  onScrolled(): void
  onRunningChange?(running: boolean): void
}
