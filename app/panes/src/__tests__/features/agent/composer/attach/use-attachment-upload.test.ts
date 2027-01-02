import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useAttachmentUpload } from '@/features/agent/composer/attach/use-attachment-upload'
import { uploadAttachmentMarkdown } from '@/features/agent/composer/attach/attachment-upload'
import {
  forgetDraftFiles,
  storedDraftFiles,
} from '@/features/agent/composer/draft/persist/draft-file'
import { ApiError } from '@/lib/errors/problem/api-error'
import {
  expectMigratingShown,
  expectReported,
  migratingRefusal,
  refusal,
  UNWORDED,
  watchToasts,
} from '@/__tests__/__fixtures__/daemon/reports'

vi.mock('@/features/agent/composer/attach/attachment-upload', () => ({
  uploadAttachmentMarkdown: vi.fn(),
}))

let toastError: ReturnType<typeof watchToasts>

beforeEach(async () => {
  await forgetDraftFiles('c1')
  vi.mocked(uploadAttachmentMarkdown).mockReset()
  toastError?.mockRestore()
  toastError = watchToasts()
})

const COULD_NOT_ATTACH = 'Could not attach that file'
const PNG_MARKDOWN = '![a.png](chats/c1/attachments/x-a.png)'
const png = () => new File(['bytes'], 'a.png', { type: 'image/png' })

type Wiring = 'plain' | 'preview'

function mount(wiring: Wiring) {
  const calls = { onInsert: vi.fn(), onInsertPendingImage: vi.fn(), onSettlePendingImage: vi.fn() }
  const options = wiring === 'preview' ? calls : { onInsert: calls.onInsert }
  const { result } = renderHook(() => useAttachmentUpload({ wsId: 'w1', chatId: 'c1', ...options }))
  return { ...calls, result }
}

describe('useAttachmentUpload', () => {
  it.each(['plain', 'preview'] as const)(
    'keeps a %s file that cannot reach the computer with the message, without a toast',
    async (wiring) => {
      const away = new ApiError('away', 503, 'host_unreachable')
      vi.mocked(uploadAttachmentMarkdown).mockRejectedValue(away)
      const { onInsert, onSettlePendingImage, result } = mount(wiring)

      await act(async () => {
        await result.current.uploadAndInsert({ file: png() })
      })

      expect((await storedDraftFiles('c1'))?.map(({ name }) => name)).toEqual(['a.png'])
      expect(onInsert).not.toHaveBeenCalled()
      expect(onSettlePendingImage.mock.calls.map(([, markdown]) => markdown)).toEqual(
        wiring === 'preview' ? [null] : [],
      )
      expect(toastError).not.toHaveBeenCalled()
    },
  )

  it('inserts the resolved markdown on a successful upload', async () => {
    vi.mocked(uploadAttachmentMarkdown).mockResolvedValue(PNG_MARKDOWN)
    const { onInsert, result } = mount('plain')
    const file = png()

    await act(async () => {
      await result.current.uploadAndInsert({ file })
    })

    expect(uploadAttachmentMarkdown).toHaveBeenCalledWith('w1', 'c1', { file })
    expect(onInsert).toHaveBeenCalledWith(PNG_MARKDOWN)
    expect(toastError).not.toHaveBeenCalled()
  })

  it.each([
    ['the daemon’s reason', refusal('413 Payload Too Large'), '413 Payload Too Large'],
    [
      'an unreachable daemon for an upload that threw no Error',
      UNWORDED,
      'Crowbar could not reach the daemon — try again.',
    ],
  ])('reports %s and does not insert', async (_, rejection, reason) => {
    vi.mocked(uploadAttachmentMarkdown).mockRejectedValue(rejection)
    const { onInsert, result } = mount('plain')

    await act(async () => {
      await result.current.uploadAndInsert({ path: '/tmp/a.png' })
    })

    expectReported(toastError, COULD_NOT_ATTACH, reason)
    expect(onInsert).not.toHaveBeenCalled()
  })

  it('an upload refused while the daemon migrates shows the migrating state, not a toast', async () => {
    vi.mocked(uploadAttachmentMarkdown).mockRejectedValue(migratingRefusal())
    const { result } = mount('plain')

    await act(async () => {
      await result.current.uploadAndInsert({ path: '/tmp/a.png' })
    })

    expectMigratingShown(toastError)
  })
})

describe('useAttachmentUpload — optimistic image preview', () => {
  it('inserts a pending image immediately, before the upload resolves, for an image file', async () => {
    let resolveUpload!: (markdown: string) => void
    vi.mocked(uploadAttachmentMarkdown).mockReturnValue(
      new Promise((resolve) => {
        resolveUpload = resolve
      }),
    )
    const { onInsert, onInsertPendingImage, onSettlePendingImage, result } = mount('preview')

    let uploadPromise!: Promise<void>
    act(() => {
      uploadPromise = result.current.uploadAndInsert({ file: png() })
    })

    expect(onInsertPendingImage).toHaveBeenCalledTimes(1)
    const [objectUrl, alt] = onInsertPendingImage.mock.calls[0]!
    expect(typeof objectUrl).toBe('string')
    expect(alt).toBe('a.png')
    expect(onInsert).not.toHaveBeenCalled()
    expect(onSettlePendingImage).not.toHaveBeenCalled()

    resolveUpload(PNG_MARKDOWN)
    await act(async () => {
      await uploadPromise
    })

    expect(onSettlePendingImage).toHaveBeenCalledWith(objectUrl, PNG_MARKDOWN)
  })

  it('settles the pending image to null (not a toast-only failure) when the upload fails', async () => {
    vi.mocked(uploadAttachmentMarkdown).mockRejectedValue(refusal('413 Payload Too Large'))
    const { onInsertPendingImage, onSettlePendingImage, result } = mount('preview')

    await act(async () => {
      await result.current.uploadAndInsert({ file: png() })
    })

    const [objectUrl] = onInsertPendingImage.mock.calls[0]!
    expect(onSettlePendingImage).toHaveBeenCalledWith(objectUrl, null)
    expectReported(toastError, COULD_NOT_ATTACH, '413 Payload Too Large')
  })

  it.each([
    [
      'a non-image file',
      { file: new File(['bytes'], 'report.pdf', { type: 'application/pdf' }) },
      '[report.pdf](chats/c1/attachments/report.pdf)',
    ],
    ['a path input', { path: '/tmp/a.png' }, '![a.png](chats/c1/attachments/a.png)'],
  ])(
    'does not use the optimistic path for %s, even with callbacks supplied',
    async (_, input, markdown) => {
      vi.mocked(uploadAttachmentMarkdown).mockResolvedValue(markdown)
      const { onInsert, onInsertPendingImage, result } = mount('preview')

      await act(async () => {
        await result.current.uploadAndInsert(input)
      })

      expect(onInsertPendingImage).not.toHaveBeenCalled()
      expect(onInsert).toHaveBeenCalledWith(markdown)
    },
  )
})
