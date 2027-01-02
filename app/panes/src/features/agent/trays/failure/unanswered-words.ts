import type { UnansweredSend } from '@/features/agent/stores/sending/unanswered/unanswered-send'

const NO_ANSWER = 'There was no clear answer.'

const TAKEN_BACK = {
  headline: 'It is not clear if this was taken back',
  hint: `${NO_ANSWER} The text stays here until that is known.`,
}
const NOT_SURE = {
  headline: 'This message may not have arrived',
  hint: `${NO_ANSWER} If it did arrive, sending it again will not repeat it.`,
}
const NOT_SURE_OF_SEVERAL = {
  headline: 'These messages may not have arrived',
  hint: `${NO_ANSWER} Those that did arrive are not repeated when you send them again.`,
}

export function unansweredWords(sends: UnansweredSend[]): typeof NOT_SURE {
  if (sends.every((send) => send.takingBack)) return TAKEN_BACK
  return sends.length === 1 ? NOT_SURE : NOT_SURE_OF_SEVERAL
}
