import { beforeEach, describe, expect, it, vi } from 'vitest'
import { uploadChatAttachment } from '@/features/agent/api/upload/upload-chat-attachment'
import { uploadDraftFiles } from '@/features/agent/composer/attach/upload-draft-files'

vi.mock('@/features/agent/api/upload/upload-chat-attachment', () => ({
  uploadChatAttachment: vi.fn(),
}))

const files = ['a.txt', 'b.txt'].map((name) => new File(['x'], name, { type: 'text/plain' }))
const PICKED = { path: '/tmp/7f3a.png', name: 'Holiday.png', size: 200 }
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

  it.each([
    { name: 'the bytes of a file', held: files[0], input: { file: files[0] } },
    { name: 'the name and the size of a picked file', held: PICKED, input: PICKED },
  ])('hands on $name', async ({ held, input }) => {
    vi.mocked(uploadChatAttachment).mockResolvedValue(uploaded('Holiday.png'))

    await uploadDraftFiles('w1', 'c1', [held])

    expect(vi.mocked(uploadChatAttachment).mock.calls[0]?.[0].input).toEqual(input)
  })

  it('rejects when one upload fails', async () => {
    vi.mocked(uploadChatAttachment)
      .mockResolvedValueOnce(uploaded('a.txt'))
      .mockRejectedValueOnce(new Error('refused'))

    await expect(uploadDraftFiles('w1', 'c1', files)).rejects.toThrow('refused')
  })
})
