import type { SendingItem } from '@/features/agent/stores/item/work/sending-item'

export type Retractable =
  | { kind: 'in_flight'; item: SendingItem }
  | { kind: 'held'; requestId: string; text: string }
  | { kind: 'stop' }
