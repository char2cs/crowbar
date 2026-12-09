import { describe, expect, it, vi } from 'vitest'
import { deliverRead } from '@/review/lib/deliver-read'

describe('deliverRead', () => {
  it.each([
    ['delivers the value of a live watch', false, 1],
    ['drops the value of a cancelled watch', true, 0],
  ])('%s', async (_name, cancelled, delivered) => {
    const arrived = vi.fn()

    await deliverRead(Promise.resolve('value'), { arrived }, { cancelled })

    expect(arrived).toHaveBeenCalledTimes(delivered)
    if (delivered) expect(arrived).toHaveBeenCalledWith('value')
  })

  it('delivers nothing when the read fails', async () => {
    const arrived = vi.fn()

    await expect(
      deliverRead(Promise.reject(new Error('offline')), { arrived }, { cancelled: false }),
    ).resolves.toBeUndefined()

    expect(arrived).not.toHaveBeenCalled()
  })
})
