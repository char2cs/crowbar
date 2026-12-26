export interface CommitDraft {
  message: string
  skipped: ReadonlySet<string>
  paths: string[]
  setMessage(message: string): void
  togglePath(path: string): void
  clear(): void
}
