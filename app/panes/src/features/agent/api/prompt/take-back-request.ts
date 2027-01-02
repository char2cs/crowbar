import type { RetractReach } from '@/features/agent/api/chat/retract-reach'

export interface TakeBackRequest {
  requestId: string
  takeBack: string
  reach: RetractReach
}
