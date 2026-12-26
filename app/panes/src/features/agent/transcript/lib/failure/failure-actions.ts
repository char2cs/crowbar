export interface FailureActions {
  retry(requestId: string): void
  openTerminal(): void
  newConversation(): void
}
