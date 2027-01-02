import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { uploadAttachmentMarkdown } from '@/features/agent/composer/attach/attachment-upload'
import {
  changeDraftFiles,
  forgetDraftFiles,
  storedDraftFiles,
} from '@/features/agent/composer/draft/persist/draft-file'
import { registerHostFailureReporting } from '@/lib/errors/host-failure-reporting'
import { ApiError } from '@/lib/errors/problem/api-error'
import { useStagedUploads } from '@/features/agent/composer/attach/use-staged-uploads'
import { UNREACHED } from '@/lib/errors/report'
import { UserFacingError } from '@/lib/errors/user-facing-error'

vi.mock('@/features/agent/composer/attach/attachment-upload', () => ({
  uploadAttachmentMarkdown: vi.fn(),
}))

type Upload = typeof uploadAttachmentMarkdown
type Options = NonNullable<Parameters<Upload>[3]>

const MARKDOWN = '[a.txt](chats/c1/attachments/x-a.txt)'
const LIMIT_BYTES = 25 * 1024 * 1024

const text = (name = 'a.txt', size = 5) => new File([new Uint8Array(size)], name)
const mount = () => renderHook(() => useStagedUploads('w1', 'c1'))
const lastOptions = (): Options => vi.mocked(uploadAttachmentMarkdown).mock.calls.at(-1)![3]!

const away = new ApiError('the remote host is unreachable', 503, 'host_unreachable')
const waitingNames = async () => (await storedDraftFiles('c1'))?.map(({ name }) => name)

beforeEach(async () => {
  await forgetDraftFiles('c1')
  vi.mocked(uploadAttachmentMarkdown).mockReset()
  vi.mocked(uploadAttachmentMarkdown).mockResolvedValue(MARKDOWN)
})

describe('useStagedUploads', () => {
  it('stages a file as uploading, then done with its markdown', async () => {
    const hook = mount()

    act(() => hook.result.current.stage({ file: text() }))
    expect(hook.result.current.items[0]).toMatchObject({
      name: 'a.txt',
      bytes: 5,
      status: 'uploading',
    })
    await vi.waitFor(() =>
      expect(hook.result.current.items[0]).toMatchObject({ status: 'done', markdown: MARKDOWN }),
    )
    expect(vi.mocked(uploadAttachmentMarkdown).mock.calls[0].slice(0, 3)).toEqual([
      'w1',
      'c1',
      { file: expect.any(File) },
    ])
  })

  it('names a dropped path and leaves its size unknown', () => {
    const hook = mount()

    act(() => hook.result.current.stage({ path: '/home/me/notes.md' }))

    expect(hook.result.current.items[0]).toMatchObject({ name: 'notes.md', bytes: null })
  })

  it('refuses a file over the limit without uploading it', () => {
    const hook = mount()

    act(() => hook.result.current.stage({ file: text('big.bin', LIMIT_BYTES + 1) }))

    expect(hook.result.current.items[0]).toMatchObject({
      status: 'bad',
      problem: 'too large, the limit is 25 MB',
    })
    expect(uploadAttachmentMarkdown).not.toHaveBeenCalled()
  })

  it('shows the bytes sent so far', async () => {
    vi.mocked(uploadAttachmentMarkdown).mockReturnValue(new Promise(() => {}))
    const hook = mount()
    act(() => hook.result.current.stage({ file: text() }))

    act(() => lastOptions().onProgress?.(3, 5))

    expect(hook.result.current.items[0].loaded).toBe(3)
  })

  it.each([
    ['a worded failure', new UserFacingError('Server said no'), 'Server said no'],
    ['an unexplained error', new Error('boom'), 'Something went wrong — details are in the log'],
    ['a rejection that is no error', 'boom', UNREACHED],
  ])('marks %s as bad and retries it', async (_, failure, problem) => {
    vi.mocked(uploadAttachmentMarkdown).mockRejectedValueOnce(failure)
    const hook = mount()

    act(() => hook.result.current.stage({ file: text() }))
    await vi.waitFor(() =>
      expect(hook.result.current.items[0]).toMatchObject({ status: 'bad', problem }),
    )
    act(() => hook.result.current.items[0].retry?.())

    expect(hook.result.current.items[0]).toMatchObject({ status: 'uploading', problem: undefined })
    await vi.waitFor(() => expect(hook.result.current.items[0].status).toBe('done'))
    expect(uploadAttachmentMarkdown).toHaveBeenCalledTimes(2)
  })

  it('reuses one upload id across retries', async () => {
    vi.mocked(uploadAttachmentMarkdown).mockRejectedValueOnce(new Error('boom'))
    const hook = mount()
    act(() => hook.result.current.stage({ file: text() }))
    await vi.waitFor(() => expect(hook.result.current.items[0].status).toBe('bad'))

    act(() => hook.result.current.items[0].retry?.())

    const [first, second] = vi
      .mocked(uploadAttachmentMarkdown)
      .mock.calls.map((call) => call[3]?.id)
    expect(first).toBe(second)
  })

  it('removes a file and aborts its upload', () => {
    vi.mocked(uploadAttachmentMarkdown).mockReturnValue(new Promise(() => {}))
    const hook = mount()
    act(() => hook.result.current.stage({ file: text() }))
    const { signal } = lastOptions()

    act(() => hook.result.current.remove(hook.result.current.items[0].id))

    expect(hook.result.current.items).toEqual([])
    expect(signal?.aborted).toBe(true)
  })

  it('aborts every upload and does not mark them failed', async () => {
    let reject: (reason: unknown) => void = () => {}
    vi.mocked(uploadAttachmentMarkdown).mockReturnValue(new Promise((_, fail) => (reject = fail)))
    const hook = mount()
    act(() => hook.result.current.stage({ file: text() }))
    const { signal } = lastOptions()

    act(() => hook.result.current.abortAll())
    await act(async () => reject(new Error('aborted')))

    expect(signal?.aborted).toBe(true)
    expect(hook.result.current.items[0].status).toBe('uploading')
  })

  it('keeps a file that cannot reach the computer, past the sheet that took it', async () => {
    const note = vi.fn()
    registerHostFailureReporting({ words: () => null, note })
    vi.mocked(uploadAttachmentMarkdown).mockRejectedValueOnce(away)
    const hook = mount()

    act(() => hook.result.current.stage({ file: text() }))

    await vi.waitFor(() =>
      expect(hook.result.current.items).toEqual([
        expect.objectContaining({ name: 'a.txt', bytes: 5, status: 'waiting' }),
      ]),
    )
    expect(note).toHaveBeenCalledWith(away)
    act(() => hook.result.current.abortAll())
    hook.unmount()
    await expect(waitingNames()).resolves.toEqual(['a.txt'])
    await vi.waitFor(() => expect(mount().result.current.items).toHaveLength(1))
  })

  it('lets go of a waiting file when it is removed', async () => {
    await changeDraftFiles('c1', () => [text('a.txt'), text('b.txt')])
    const hook = mount()

    act(() => hook.result.current.remove(hook.result.current.items[0].id))

    await vi.waitFor(async () => expect(await waitingNames()).toEqual(['b.txt']))
    expect(hook.result.current.items.map(({ name }) => name)).toEqual(['b.txt'])
  })

  it('gives each staged file its own id', () => {
    const hook = mount()

    act(() => {
      hook.result.current.stage({ file: text('a.txt') })
      hook.result.current.stage({ file: text('b.txt') })
    })

    expect(hook.result.current.items.map((item) => item.id)).toEqual([0, 1])
  })
})
