import type { SlotUnanswered } from '../slot-unanswered.js'

export interface SlotFooterState {
  waiting: string[]
  didNotAnswer: SlotUnanswered[]
}
