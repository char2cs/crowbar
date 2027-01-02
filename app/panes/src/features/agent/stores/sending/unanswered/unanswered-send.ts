import type { SendingItem } from '@/features/agent/stores/item/work/sending-item'

export interface UnansweredSend extends SendingItem {
  busy?: true
  takeBack?: { id: string; isKept: boolean }
  isUnsaved?: true
}
