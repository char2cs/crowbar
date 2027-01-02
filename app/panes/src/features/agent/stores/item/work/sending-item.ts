import type { PromptInput } from '@/features/agent/stores/prompt/prompt-input'

export interface SendingItem extends PromptInput {
  requestId: string
  wsId: string
  enteredAt?: string
  acked?: true
  retryOf?: string
  carried?: true
}
