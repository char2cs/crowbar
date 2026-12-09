import { describe, expect, it, vi } from 'vitest'
import { InflightRequests } from '@/review/lib/inflight-requests'

describe('InflightRequests', () => {
  it('runs one request for concurrent callers of the same key', async () => {
    const inflight = new InflightRequests<string>()
    const start = vi.fn().mockResolvedValue('done')

    const [first, second] = await Promise.all([
      inflight.share('k', start),
      inflight.share('k', start),
    ])

    expect([first, second]).toEqual(['done', 'done'])
    expect(start).toHaveBeenCalledTimes(1)
  })

  it('starts a new request once the previous one has settled', async () => {
    const inflight = new InflightRequests<string>()
    const start = vi.fn().mockResolvedValueOnce('one').mockResolvedValueOnce('two')

    await expect(inflight.share('k', start)).resolves.toBe('one')
    await expect(inflight.share('k', start)).resolves.toBe('two')
  })

  it('keeps different keys apart', async () => {
    const inflight = new InflightRequests<string>()

    const results = await Promise.all([
      inflight.share('a', async () => 'A'),
      inflight.share('b', async () => 'B'),
    ])

    expect(results).toEqual(['A', 'B'])
  })

  it('forgets a failed request so the next caller retries', async () => {
    const inflight = new InflightRequests<string>()
    const start = vi.fn().mockRejectedValueOnce(new Error('boom')).mockResolvedValueOnce('ok')

    await expect(inflight.share('k', start)).rejects.toThrow('boom')
    await expect(inflight.share('k', start)).resolves.toBe('ok')
  })
})
