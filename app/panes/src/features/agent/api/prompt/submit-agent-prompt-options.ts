export interface SubmitAgentPromptOptions {
  wsId: string
  id: string
  text: string
  clientRequestId: string
  provider?: string
  model?: string
  effort?: string
  retryOf?: string
}
