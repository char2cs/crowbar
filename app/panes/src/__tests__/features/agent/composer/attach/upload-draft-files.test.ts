import { beforeEach, describe, expect, it, vi } from 'vitest'
import { uploadChatAttachment } from '@/features/agent/api/upload/upload-chat-attachment'
import { uploadDraftFiles } from '@/features/agent/composer/attach/upload-draft-files'

vi.mock('@/features/agent/api/upload/upload-chat-attachment', () => ({
  uploadChatAttachment: vi.fn(),
}))

const files = ['a.txt', 'b.txt'].map((name) => new File(['x'], name, { type: 'text/plain' }))
const uploaded = (name: string) => ({
  ref: `ref/${name}`,
  filename: name,
  size: 1,
  contentType: 'text/plain',
})

beforeEach(() => {
  vi.mocked(uploadChatAttachment).mockReset()
})

describe('uploadDraftFiles', () => {
  it('answers each file’s markdown in order', async () => {
    let first = () => {}
    vi.mocked(uploadChatAttachment)
      .mockImplementationOnce(
        () => new Promise((resolve) => (first = () => resolve(uploaded('a.txt')))),
      )
      .mockImplementationOnce(async () => {
        first()
        return uploaded('b.txt')
      })

    await expect(uploadDraftFiles('w1', 'c1', files)).resolves.toEqual([
      '[a.txt](ref/a.txt)',
      '[b.txt](ref/b.txt)',
    ])
  })

  it('hands on the name and the size of a picked file', async () => {
    vi.mocked(uploadChatAttachment).mockResolvedValue(uploaded('Holiday.png'))
    const picked = { path: '/tmp/7f3a.png', name: 'Holiday.png', size: 200 }

    await uploadDraftFiles('w1', 'c1', [picked])

    expect(vi.mocked(uploadChatAttachment).mock.calls[0]?.[0].input).toEqual(picked)
  })

  it('rejects when one upload fails', async () => {
    vi.mocked(uploadChatAttachment)
      .mockResolvedValueOnce(uploaded('a.txt'))
      .mockRejectedValueOnce(new Error('refused'))

    await expect(uploadDraftFiles('w1', 'c1', files)).rejects.toThrow('refused')
  })
})
