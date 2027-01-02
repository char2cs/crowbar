export interface QueuedMessage {
  requestId: string
  text: string
  retryOf?: string
}
