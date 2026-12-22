import type { SlotUnanswered } from '../slot-unanswered'

export interface SlotFooterState {
  waiting: string[]
  didNotAnswer: SlotUnanswered[]
}
