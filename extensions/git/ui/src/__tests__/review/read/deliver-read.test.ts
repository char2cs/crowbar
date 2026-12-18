import { describe, expect, it, vi } from 'vitest'
import { deliverRead } from '@/review/read/deliver-read'

describe('deliverRead', () => {
  it.each([
    ['delivers the value of a live watch', false, 1],
    ['drops the value of a cancelled watch', true, 0],
  ])('%s', async (_name, cancelled, delivered) => {
    const arrived = vi.fn()

    await deliverRead(Promise.resolve('value'), { arrived, failed: vi.fn() }, { cancelled })

    expect(arrived).toHaveBeenCalledTimes(delivered)
    if (delivered) expect(arrived).toHaveBeenCalledWith('value')
  })

  it.each([
    ['reports the failure of a live watch', false, 1],
    ['drops the failure of a cancelled watch', true, 0],
  ])('%s', async (_name, cancelled, reported) => {
    const arrived = vi.fn()
    const failed = vi.fn()
    const error = new Error('offline')

    await deliverRead(Promise.reject(error), { arrived, failed }, { cancelled })

    expect(arrived).not.toHaveBeenCalled()
    expect(failed).toHaveBeenCalledTimes(reported)
    if (reported) expect(failed).toHaveBeenCalledWith(error)
  })
})
