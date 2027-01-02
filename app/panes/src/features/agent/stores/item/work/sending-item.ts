import type { PromptInput } from '@/features/agent/stores/prompt/prompt-input'

export interface SendingItem extends PromptInput {
  requestId: string
  wsId: string
  enteredAt?: string
  place?: number
  unsent?: true
  acked?: true
  again?: true
  retryOf?: string
  carried?: true
}
