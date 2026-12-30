import { describe, expect, it } from 'vitest'
import { isFilled, refuse } from '@/sdk/host/refusal'

describe('refuse', () => {
  it('rejects with the sentence, as a fault in what was asked', async () => {
    await expect(refuse('Name a row.')).rejects.toMatchObject({
      name: 'PaneRequestError',
      code: 'InvalidParams',
      message: 'Name a row.',
    })
  })
})

describe('isFilled', () => {
  it.each([
    ['text', 'a', true],
    ['nothing', '', false],
    ['blank text', ' \n', false],
    ['no text at all', 7, false],
    ['nothing at all', undefined, false],
  ])('tells %s', (_, value, filled) => {
    expect(isFilled(value)).toBe(filled)
  })
})
