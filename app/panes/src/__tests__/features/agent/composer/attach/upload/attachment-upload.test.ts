import { beforeEach, describe, expect, it, vi } from 'vitest'
import { uploadAttachmentMarkdown } from '@/features/agent/composer/attach/upload/attachment-upload'
import { uploadChatAttachment } from '@/features/agent/api/upload/upload-chat-attachment'

vi.mock('@/features/agent/api/upload/upload-chat-attachment', () => ({
  uploadChatAttachment: vi.fn(),
}))

beforeEach(() => {
  vi.mocked(uploadChatAttachment).mockReset()
})

describe('uploadAttachmentMarkdown', () => {
  it('resolves a small, well-formed CSV FILE inline as a markdown table, without uploading', async () => {
    const file = new File(['name,age\nAda,36\n'], 'people.csv', { type: 'text/csv' })

    const markdown = await uploadAttachmentMarkdown('w1', 'c1', { file })

    expect(markdown).toBe('| name | age |\n| --- | --- |\n| Ada | 36 |')
    expect(uploadChatAttachment).not.toHaveBeenCalled()
  })

  it('falls through to upload for a CSV FILE too large/malformed to inline', async () => {
    vi.mocked(uploadChatAttachment).mockResolvedValue({
      ref: 'chats/c1/attachments/x-huge.csv',
      filename: 'huge.csv',
      size: 999,
      contentType: 'text/csv',
    })
    const file = new File(['a,b\n1\n'], 'huge.csv', { type: 'text/csv' })

    const markdown = await uploadAttachmentMarkdown('w1', 'c1', { file })

    expect(uploadChatAttachment).toHaveBeenCalledWith({ wsId: 'w1', chatId: 'c1', input: { file } })
    expect(markdown).toBe('[huge.csv](chats/c1/attachments/x-huge.csv)')
  })

  it.each([
    ['an image', 'a.png', 'image/png', '![a.png](chats/c1/attachments/x-a.png)'],
    ['a non-image', 'b.pdf', 'application/pdf', '[b.pdf](chats/c1/attachments/x-b.pdf)'],
  ])(
    'uploads a non-CSV file and returns the right markdown for %s',
    async (_, name, type, expected) => {
      vi.mocked(uploadChatAttachment).mockResolvedValue({
        ref: `chats/c1/attachments/x-${name}`,
        filename: name,
        size: 10,
        contentType: type,
      })
      const file = new File(['bytes'], name, { type })

      const markdown = await uploadAttachmentMarkdown('w1', 'c1', { file })

      expect(markdown).toBe(expected)
    },
  )

  it('always uploads a {path} input, never attempting CSV resolution', async () => {
    vi.mocked(uploadChatAttachment).mockResolvedValue({
      ref: 'chats/c1/attachments/x-report.csv',
      filename: 'report.csv',
      size: 30,
      contentType: 'text/csv',
    })

    const markdown = await uploadAttachmentMarkdown('w1', 'c1', { path: '/Users/me/report.csv' })

    expect(uploadChatAttachment).toHaveBeenCalledWith({
      wsId: 'w1',
      chatId: 'c1',
      input: { path: '/Users/me/report.csv' },
    })
    expect(markdown).toBe('[report.csv](chats/c1/attachments/x-report.csv)')
  })
})
