export interface PromptActions {
  retry(requestId: string): void
  edit(requestId: string, text: string): void
}
