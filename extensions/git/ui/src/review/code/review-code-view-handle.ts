export interface ReviewCodeViewHandle {
  revealLine(path: string, lineNumber: number, side: 'old' | 'new'): void
  revealFile(path: string): void
}
