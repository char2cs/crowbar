import { describe, expect, test } from 'bun:test'
import { Signal } from './signal.mjs'

describe('waiting for the computer', () => {
  test.each([
    ['at once when it is already true', 0],
    ['after the ring that makes it true', 2],
  ])('ends %s', async (_, rings) => {
    const signal = new Signal()
    let asked = 0
    const waiting = signal.until('be ready', () => {
      asked += 1
      if (asked <= rings) queueMicrotask(() => signal.ring())
      return asked > rings ? asked : null
    })
    expect(await waiting).toBe(rings + 1)
    expect(signal.watchers.size).toBe(0)
  })

  test('says what it waited for and what went wrong', async () => {
    const waiting = new Signal().until(
      'have a thread',
      () => {
        throw new Error('no such space')
      },
      1,
    )
    await expect(waiting).rejects.toThrow('the computer never came to have a thread: no such space')
  })
})
