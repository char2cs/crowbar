import { beforeEach, describe, expect, it } from 'vitest'
import { writeDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { claimOpenOf } from '@/features/agent/composer/new-thread-footer/chip/claim-open'
import { useAutoOpened } from '@/features/agent/composer/new-thread-footer/feed/footer-values'

beforeEach(() => {
  localStorage.clear()
  useAutoOpened.setState({}, true)
})

describe('claimOpenOf', () => {
  it.each([
    ['nothing typed', '', false],
    ['a message begun', 'fix it', true],
  ])('grants a card its one opening, with %s', (_name, message, typed) => {
    writeDraft('d1', message)

    expect(claimOpenOf('d1')()).toEqual({ typed })
    expect(claimOpenOf('d1')()).toBe(false)
  })
})
