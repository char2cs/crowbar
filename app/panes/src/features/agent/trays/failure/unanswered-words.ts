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

const NOT_SAVED = 'This device could not save it, so the text is lost if this page closes.'

function wordsOf(sends: UnansweredSend[]): typeof NOT_SURE {
  if (sends.every((send) => send.takeBack)) return TAKEN_BACK
  return sends.length === 1 ? NOT_SURE : NOT_SURE_OF_SEVERAL
}

export function unansweredWords(sends: UnansweredSend[]): typeof NOT_SURE {
  const words = wordsOf(sends)
  if (!sends.some((send) => send.isUnsaved)) return words
  return { ...words, hint: `${words.hint} ${NOT_SAVED}` }
}
