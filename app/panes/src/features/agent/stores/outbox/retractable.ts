import type { OutboxItem } from '@/features/agent/stores/item/work/outbox-item'

export type Retractable =
  | { kind: 'unsent'; item: OutboxItem }
  | { kind: 'in_flight'; item: OutboxItem }
  | { kind: 'held'; requestId: string; text: string }
  | { kind: 'stop' }
