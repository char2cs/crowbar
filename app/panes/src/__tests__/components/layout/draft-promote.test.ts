import { beforeEach, describe, expect, it, vi } from 'vitest'
import { promoteDraftThread } from '@/components/layout/draft-promote'
import { useDraftSendingStore } from '@/components/layout/draft-thread'
import * as drafts from '@/components/layout/draft-thread'
import * as threads from '@/components/layout/thread-create'
import * as reports from '@/__tests__/__fixtures__/reports'

const prompt = { text: 'hello', provider: 'claude', model: '', effort: '' }
const promote = () => promoteDraftThread('p1', prompt, () => '')

beforeEach(() => {
  useDraftSendingStore.setState({}, true)
  vi.restoreAllMocks()
  vi.spyOn(drafts, 'draftOfPane').mockReturnValue({ draftId: 'd1' } as never)
})

describe('promoteDraftThread', () => {
  it('promotes a draft once at a time and reports it sending until it settles', async () => {
    let fail = () => {}
    const created = vi
      .spyOn(threads, 'startThread')
      .mockImplementationOnce(
        () => new Promise<void>((_, reject) => (fail = () => reject(new Error('refused')))),
      )
      .mockResolvedValue()
    const first = promote()
    expect(useDraftSendingStore.getState().d1).toBe(true)

    await promote()
    expect(created).toHaveBeenCalledOnce()

    fail()
    await expect(first).rejects.toThrow('refused')
    expect(useDraftSendingStore.getState().d1).toBe(false)

    await promote()
    expect(created).toHaveBeenCalledTimes(2)
  })

  it('counts a prompt as taken once its chat exists, reporting what failed after', async () => {
    const reported = reports.watchToasts()
    vi.spyOn(console, 'error').mockImplementation(() => {})
    vi.spyOn(drafts, 'finishDraftThread').mockRejectedValue(reports.refusal('storage is full'))
    vi.spyOn(threads, 'startThread').mockImplementation(async (spec) => {
      await spec.onCreated?.('c1')
    })

    await expect(promote()).resolves.toBe(true)

    reports.expectReported(reported, 'Could not send that prompt', 'storage is full')
    expect(useDraftSendingStore.getState().d1).toBe(false)
  })
})
