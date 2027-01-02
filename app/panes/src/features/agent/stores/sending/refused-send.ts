import type { SendFailure } from '@/features/agent/stores/sending/send-failure'

export interface RefusedSend {
  failure: SendFailure
}
