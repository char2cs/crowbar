import type { SlotUnanswered } from '../composer/slot-unanswered'

export interface SlotFooterState {
  waiting: string[]
  didNotAnswer: SlotUnanswered[]
}
