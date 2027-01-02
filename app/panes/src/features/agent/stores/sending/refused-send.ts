import type { SendFailure } from '@/features/agent/stores/sending/send-failure'

export interface RefusedSend {
  requestId: string
  text: string
  failure: SendFailure
}
