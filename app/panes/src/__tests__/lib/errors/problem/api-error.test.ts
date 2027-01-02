import { describe, expect, it } from 'vitest'
import { ApiError, isMissingRouteError, isNotFoundError } from '@/lib/errors/problem/api-error'

describe('ApiError', () => {
  it.each([
    { name: 'maps a known status to its code', error: new ApiError('m', 409), code: 'conflict' },
    { name: 'maps an unknown status to internal', error: new ApiError('m', 418), code: 'internal' },
    {
      name: 'prefers the daemon code over the status',
      error: new ApiError('m', 409, 'chat_busy'),
      code: 'chat_busy',
    },
  ])('$name', ({ error, code }) => {
    expect(error.problem).toEqual({ code, message: 'm' })
  })

  it.each([
    { name: 'carries data and host id', context: { data: { a: 1 }, hostId: 'h1' } },
    { name: 'has neither without a context', context: undefined },
  ])('$name', ({ context }) => {
    const error = new ApiError('m', 500, undefined, context)
    expect({ data: error.data, hostId: error.hostId }).toEqual({
      data: context?.data,
      hostId: context?.hostId,
    })
  })
})

describe('isNotFoundError', () => {
  it.each([
    { name: 'a 404 api error', error: new ApiError('m', 404), expected: true },
    { name: 'a 500 api error', error: new ApiError('m', 500), expected: false },
    { name: 'a plain error', error: new Error('m'), expected: false },
  ])('$name', ({ error, expected }) => {
    expect(isNotFoundError(error)).toBe(expected)
  })
})

describe('isMissingRouteError', () => {
  it.each([
    { name: 'a daemon that has no such path', error: new ApiError('m', 404), expected: true },
    { name: 'a thing that is gone', error: new ApiError('m', 404, 'not_found'), expected: false },
    { name: 'a refusal', error: new ApiError('m', 409), expected: false },
  ])('$name', ({ error, expected }) => {
    expect(isMissingRouteError(error)).toBe(expected)
  })
})
