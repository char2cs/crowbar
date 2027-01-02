import { describe, expect, it } from 'vitest'
import { deferred } from '@/__tests__/__fixtures__/deferred'
import { flights } from '@/features/agent/stores/sending/unanswered/flights'

describe('flights', () => {
  it('knows a message as long as one of its requests runs, however it ends', async () => {
    const send = deferred<void>()
    const takeBack = deferred<void>()
    const first = flights.during('r1', () => send.promise)
    const second = flights.during('r1', () => takeBack.promise)

    send.reject(new Error('lost'))
    await expect(first).rejects.toThrow('lost')
    expect(flights.has('r1')).toBe(true)

    takeBack.resolve()
    await second
    expect(flights.has('r1')).toBe(false)
  })
})
