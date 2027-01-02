import { beforeEach, describe, expect, it, vi } from 'vitest'
import * as upload from '@/features/agent/composer/attach/attachment-upload'
import { uploadOrWait } from '@/features/agent/composer/attach/upload-or-wait'
import {
  forgetDraftFiles,
  storedDraftFiles,
} from '@/features/agent/composer/draft/persist/draft-file'
import { ApiError } from '@/lib/errors/problem/api-error'

const file = new File(['x'], 'a.txt')
const away = new ApiError('away', 503, 'host_unreachable')
const refused = new ApiError('no', 413, 'too_large')

beforeEach(async () => {
  vi.restoreAllMocks()
  await forgetDraftFiles('c1')
})

describe('uploadOrWait', () => {
  it('answers with the link of a file that arrived', async () => {
    vi.spyOn(upload, 'uploadAttachmentMarkdown').mockResolvedValue('[a.txt](ref)')
    await expect(uploadOrWait('w1', 'c1', { file })).resolves.toBe('[a.txt](ref)')
    await expect(storedDraftFiles('c1')).resolves.toBeUndefined()
  })

  it.each([
    ['a picked file', { file }, 'a.txt'],
    ['a dropped path', { path: '/tmp/b.md' }, 'b.md'],
  ])('keeps %s while the computer is away', async (_case, input, name) => {
    vi.spyOn(upload, 'uploadAttachmentMarkdown').mockRejectedValue(away)
    await expect(uploadOrWait('w1', 'c1', input)).resolves.toBeNull()
    expect((await storedDraftFiles('c1'))?.map((kept) => kept.name)).toEqual([name])
  })

  it.each([
    ['one the computer refuses', refused, undefined],
    ['one that was called off', away, { signal: AbortSignal.abort() }],
  ])('keeps nothing of %s', async (_case, failure, options) => {
    vi.spyOn(upload, 'uploadAttachmentMarkdown').mockRejectedValue(failure)
    await expect(uploadOrWait('w1', 'c1', { file }, options)).rejects.toBe(failure)
    await expect(storedDraftFiles('c1')).resolves.toBeUndefined()
  })
})
