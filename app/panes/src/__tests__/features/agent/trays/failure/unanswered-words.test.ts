import { describe, expect, it } from 'vitest'
import { unansweredWords } from '@/features/agent/trays/failure/unanswered-words'

const sent = { requestId: 'r1', wsId: 'ws', text: 'one' }
const takenBack = { ...sent, requestId: 'r2', takingBack: true as const }

describe('unansweredWords', () => {
  it.each([
    { sends: [sent], headline: 'This message may not have arrived' },
    { sends: [sent, takenBack], headline: 'These messages may not have arrived' },
    { sends: [takenBack], headline: 'It is not clear if this was taken back' },
  ])('says $headline', ({ sends, headline }) => {
    expect(unansweredWords(sends).headline).toBe(headline)
  })
})
