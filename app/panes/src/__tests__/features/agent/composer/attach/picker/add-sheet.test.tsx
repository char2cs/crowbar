import { act, render } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enterSheetShell, leaveSheetShell } from '@/__tests__/__fixtures__/shell/sheet-shell'
import { AddSheet } from '@/features/agent/composer/attach/picker/add-sheet'
import { uploadChatAttachment } from '@/features/agent/api/upload/upload-chat-attachment'
import type { UploadedChatAttachment } from '@/features/agent/api/upload/uploaded-chat-attachment'
import {
  forgetDraftFiles,
  storedDraftFiles,
} from '@/features/agent/composer/draft/persist/draft-file'
import { ApiError } from '@/lib/errors/problem/api-error'
import { useSlotFeed } from '@/features/agent/composer/slot/slot-feed'
import type { WishAnswer } from '@/sdk/wish/answer/wish-answer'

vi.mock('@/features/agent/api/upload/upload-chat-attachment', () => ({
  uploadChatAttachment: vi.fn(),
}))

const PICTURE = { name: 'shot.png', path: '/tmp/shot.png', mime: 'image/png', bytes: 10 }
const SHOT: WishAnswer = { kind: 'addFiles', files: [PICTURE] }
const WAITING = {
  name: 'shot.png',
  detail: '10 bytes · Waiting for the computer',
  state: { kind: 'waiting' },
}
const UPLOADED: UploadedChatAttachment = {
  ref: 'chats/c1/attachments/shot.png',
  filename: 'shot.png',
  size: 10,
  contentType: 'image/png',
}

function open() {
  const shell = enterSheetShell('add')
  const actions = {
    onClose: vi.fn(),
    onInsertMarkdown: vi.fn(),
    onMentionFile: vi.fn(),
    onMentionThread: vi.fn(),
    onStartCommand: vi.fn(),
    onRestoreStash: vi.fn(),
  }
  render(<AddSheet wsId="w1" chatId="c1" {...actions} />)
  return { shell, ...actions }
}

beforeEach(async () => {
  await forgetDraftFiles('c1')
  vi.mocked(uploadChatAttachment).mockReset().mockResolvedValue(UPLOADED)
})

afterEach(() => {
  leaveSheetShell()
  useSlotFeed.setState({ actions: [] })
})

describe('AddSheet', () => {
  it('offers the pictures, the camera, the files and what a message takes', () => {
    const sketch = { extensionId: 'draw', id: 'new', label: 'Sketch', enabled: true, params: {} }
    useSlotFeed.setState({
      actions: [
        { ...sketch, icon: 'pencil' },
        { ...sketch, id: 'off', icon: 'pencil', enabled: false },
      ],
    })
    const { shell } = open()

    expect(shell.wishOf('add').sources.map(({ id, opens }) => [id, opens])).toEqual([
      ['photos', 'photos'],
      ['camera', 'camera'],
      ['files', 'files'],
      ['mention', 'nothing'],
      ['command', 'nothing'],
      ['thread', 'nothing'],
      ['restore-stash', 'nothing'],
      ['draw/new', 'nothing'],
    ])
    expect(shell.wishOf('add').attach.enabled).toBe(false)
  })

  it.each([
    ['mention', 'onMentionFile'],
    ['command', 'onStartCommand'],
    ['thread', 'onMentionThread'],
    ['restore-stash', 'onRestoreStash'],
  ] as const)('goes and does what %s says', async (source, action) => {
    const sheet = open()

    await sheet.shell.answer({ kind: 'addFrom', source })

    expect(sheet[action]).toHaveBeenCalledOnce()
    expect(sheet.onClose).toHaveBeenCalledOnce()
  })

  it('says a file waits for the computer, and keeps it when the sheet goes', async () => {
    const away = new ApiError('the remote host is unreachable', 503, 'host_unreachable')
    vi.mocked(uploadChatAttachment).mockRejectedValue(away)
    const { shell, onInsertMarkdown } = open()

    await shell.answer(SHOT)

    await vi.waitFor(() =>
      expect(shell.wishOf('add')).toMatchObject({
        files: [WAITING],
        attach: { title: 'Attach 1 file', enabled: true },
      }),
    )
    await shell.answer({ kind: 'closed' })
    expect(onInsertMarkdown).not.toHaveBeenCalled()
    await expect(storedDraftFiles('c1')).resolves.toHaveLength(1)
  })

  it('puts a picked file into the message once it is attached', async () => {
    const { shell, onInsertMarkdown, onClose } = open()

    await shell.answer(SHOT)
    expect(shell.wishOf('add')).toMatchObject({
      files: [{ name: 'shot.png', state: { kind: 'done' } }],
      attach: { title: 'Attach 1 file', enabled: true },
    })
    expect(onInsertMarkdown).not.toHaveBeenCalled()
    await shell.answer({ kind: 'attach' })

    expect(onInsertMarkdown.mock.calls.map(([markdown]) => markdown)).toEqual([
      '![shot.png](chats/c1/attachments/shot.png)',
    ])
    expect(onClose).toHaveBeenCalledOnce()
  })

  it('tells how much of a picked file is there, under the name it was picked by', async () => {
    vi.mocked(uploadChatAttachment).mockReturnValue(new Promise(() => undefined))
    const { shell } = open()
    await shell.answer({
      kind: 'addFiles',
      files: [{ name: 'Holiday.png', path: '/tmp/7f3a.png', mime: 'image/png', bytes: 200 }],
    })

    act(() => vi.mocked(uploadChatAttachment).mock.calls[0]?.[0].onProgress?.(150, 200))

    expect(shell.wishOf('add').files[0]).toMatchObject({
      name: 'Holiday.png',
      detail: '150 bytes of 200 bytes · Uploading…',
      state: { kind: 'uploading', percent: 75 },
    })
  })

  it('refuses a picked file over the limit before anything of it is sent', async () => {
    const { shell } = open()
    await shell.answer({ kind: 'addFiles', files: [{ ...PICTURE, bytes: 26 * 1024 * 1024 }] })

    expect(shell.wishOf('add').files[0]?.state).toEqual({ kind: 'failed', retry: false })
    expect(uploadChatAttachment).not.toHaveBeenCalled()
  })

  it('shows a file that failed, and sends it again when asked', async () => {
    vi.mocked(uploadChatAttachment).mockRejectedValueOnce(new Error('gone'))
    const { shell } = open()
    await shell.answer(SHOT)
    const [failed] = shell.wishOf('add').files
    expect(failed?.state).toEqual({ kind: 'failed', retry: true })

    await shell.answer({ kind: 'retryFile', file: failed?.id ?? '' })

    expect(shell.wishOf('add').files[0]?.state).toEqual({ kind: 'done' })
  })

  it('forgets a file that is taken off the list', async () => {
    const { shell } = open()
    await shell.answer(SHOT)

    await shell.answer({ kind: 'removeFile', file: shell.wishOf('add').files[0]?.id ?? '' })

    expect(shell.wishOf('add').files).toEqual([])
  })

  it('stops an upload when the sheet is closed', async () => {
    vi.mocked(uploadChatAttachment).mockReturnValue(new Promise(() => undefined))
    const { shell, onClose } = open()
    await shell.answer(SHOT)
    expect(shell.wishOf('add').files[0]?.state).toEqual({ kind: 'uploading', percent: 0 })

    await shell.answer({ kind: 'closed' })

    expect(vi.mocked(uploadChatAttachment).mock.calls[0]?.[0].signal?.aborted).toBe(true)
    expect(onClose).toHaveBeenCalledOnce()
  })
})
