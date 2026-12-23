import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'

export type Contributor =
  | { extensionId: string; status: 'waiting' | 'silent' }
  | { extensionId: string; status: 'ready'; footer: SlotFooter }
