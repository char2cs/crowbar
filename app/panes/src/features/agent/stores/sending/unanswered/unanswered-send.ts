import type { SendingItem } from '@/features/agent/stores/item/work/sending-item'

export interface UnansweredSend extends SendingItem {
  takingBack?: true
}
