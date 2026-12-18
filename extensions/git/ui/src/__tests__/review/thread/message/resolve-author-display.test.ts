import { describe, expect, it } from 'vitest'
import { resolveAuthorDisplay } from '@/review/thread/message/resolve-author-display'
import type { IdentityDto } from '@/review/identity/identity-dto'
import type { ReviewMessage } from '@/review/thread/model/review-message'

const ME: IdentityDto = { login: 'ada', displayName: 'Ada Lovelace', avatarUrl: 'data:me' }

function message(overrides: Partial<ReviewMessage>): ReviewMessage {
  return { id: 'm1', author: null, isAgent: false, body: 'hi', createdAt: 'c', ...overrides }
}

describe('resolveAuthorDisplay', () => {
  it.each([
    {
      name: 'an agent keeps its picture and has no login',
      message: message({ isAgent: true, avatarUrl: 'data:agent' }),
      identity: ME,
      expected: { name: 'Agent', login: null, avatarUrl: 'data:agent', isAgent: true },
    },
    {
      name: 'the viewer shows their display name and picture',
      message: message({ author: 'ada' }),
      identity: ME,
      expected: { name: 'Ada Lovelace', login: 'ada', avatarUrl: 'data:me', isAgent: false },
    },
    {
      name: 'the message picture wins over the identity picture',
      message: message({ author: 'ada', avatarUrl: 'data:own' }),
      identity: ME,
      expected: { name: 'Ada Lovelace', login: 'ada', avatarUrl: 'data:own', isAgent: false },
    },
    {
      name: 'someone else is shown by login',
      message: message({ author: 'grace', avatarUrl: 'data:grace' }),
      identity: ME,
      expected: { name: 'grace', login: 'grace', avatarUrl: 'data:grace', isAgent: false },
    },
    {
      name: 'an unknown author without identity',
      message: message({}),
      identity: null,
      expected: { name: 'Unknown', login: null, avatarUrl: null, isAgent: false },
    },
  ])('$name', ({ message: input, identity, expected }) => {
    expect(resolveAuthorDisplay(input, identity)).toEqual(expected)
  })
})
