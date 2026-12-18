import type { PromptMoment } from '@/features/agent/api/prompt-moment'

export interface PromptInput {
  text: string
  acceptsDuring: readonly PromptMoment[]
  provider?: string
  model?: string
  effort?: string
}
