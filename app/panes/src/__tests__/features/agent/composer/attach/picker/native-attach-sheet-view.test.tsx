import { act } from 'react'
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { AttachFileModal } from '@/features/agent/composer/attach/picker/attach-file-modal'
import { uploadChatAttachment } from '@/features/agent/api/upload/upload-chat-attachment'
import type { UploadedChatAttachment } from '@/features/agent/api/upload/uploaded-chat-attachment'

const uploadedFile = (input: { file: File } | { path: string }) => {
  const name = 'file' in input ? input.file.name : input.path
  return {
    ref: `chats/c1/attachments/x-${name}`,
    filename: name,
    size: 10,
    contentType: 'file' in input ? input.file.type || 'application/octet-stream' : 'x',
  }
}

vi.mock('@/features/agent/api/upload/upload-chat-attachment', () => ({
  uploadChatAttachment: vi.fn(async ({ input }: { input: { file: File } | { path: string } }) =>
    uploadedFile(input),
  ),
}))
vi.mock('@/features/file-system/lib/tauri-file-drop', () => ({ useTauriFileDrop: vi.fn() }))

const chrome = vi.hoisted(() => ({
  native: false,
  show: vi.fn(),
  listener: null as null | ((intent: Record<string, unknown>) => void),
}))

function listenToChrome(cb: typeof chrome.listener) {
  chrome.listener = cb
  return () => {
    chrome.listener = null
  }
}

vi.mock('@/features/window/native-chrome/native-chrome-bridge', async (importOriginal) => ({
  ...(await importOriginal<
    typeof import('@/features/window/native-chrome/native-chrome-bridge')
  >()),
  hasNativeChrome: () => chrome.native,
  setNativeAttachSheet: chrome.show,
  onNativeChromeIntent: listenToChrome,
}))

afterEach(() => {
  cleanup()
  chrome.native = false
  chrome.show.mockClear()
})

function draw() {
  const props = {
    wsId: 'w1',
    chatId: 'c1',
    open: true,
    onClose: vi.fn(),
    onInsertMarkdown: vi.fn(),
  }
  return { ...render(<AttachFileModal {...props} />), props }
}

const browse = (...files: File[]) =>
  fireEvent.change(screen.getByLabelText('Choose files'), { target: { files } })

describe('AttachFileModal with the native chrome', () => {
  const sent = () => chrome.show.mock.lastCall?.[0]
  const intent = (payload: Record<string, unknown>) => act(() => chrome.listener?.(payload))
  const drawNative = () => {
    chrome.native = true
    return draw()
  }

  it('hands the native sheet the sources and limits instead of drawing a dialog', () => {
    drawNative()
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(sent()).toEqual({
      open: true,
      title: 'Attach files',
      note: 'Images, PDFs, text and code, up to 25 MB each.',
      sources: [
        { id: 'photos', title: 'Photos', icon: 'Images' },
        { id: 'camera', title: 'Camera', icon: 'Camera' },
        { id: 'files', title: 'Files', icon: 'Folder' },
      ],
      files: [],
      hint: null,
      attachLabel: 'Attach files',
      canAttach: false,
    })
  })

  it('pushes each file with its progress and enables Attach once everything landed', async () => {
    let finish: ((value: UploadedChatAttachment) => void) | undefined
    vi.mocked(uploadChatAttachment).mockImplementationOnce(
      () => new Promise((resolve) => (finish = resolve)),
    )
    drawNative()
    browse(new File(['x'], 'a.png', { type: 'image/png' }))

    const uploading = { name: 'a.png', status: 'uploading', percent: null, canRetry: false }
    await waitFor(() =>
      expect(sent()).toMatchObject({
        files: [uploading],
        hint: 'Uploading 0 of 1…',
        canAttach: false,
      }),
    )
    await act(async () =>
      finish?.({ ...uploadedFile({ path: 'a.png' }), contentType: 'image/png' }),
    )
    const done = { name: 'a.png', status: 'done', detail: '1 KB · Uploaded' }
    await waitFor(() =>
      expect(sent()).toMatchObject({
        files: [done],
        hint: null,
        attachLabel: 'Attach 1 file',
        canAttach: true,
      }),
    )
  })

  it.each([
    { intent: 'attachFiles', inserts: true },
    { intent: 'closeAttachSheet', inserts: false },
  ])('routes the sheet intent $intent', async ({ intent: type, inserts }) => {
    const { props } = drawNative()
    browse(new File(['hello'], 'notes.txt', { type: 'text/plain' }))
    await waitFor(() => expect(sent()?.canAttach).toBe(true))

    intent({ type })

    expect(props.onClose).toHaveBeenCalledTimes(1)
    expect(props.onInsertMarkdown).toHaveBeenCalledTimes(inserts ? 1 : 0)
    if (inserts) {
      expect(props.onInsertMarkdown).toHaveBeenCalledWith(
        '[notes.txt](chats/c1/attachments/x-notes.txt)',
      )
    }
  })

  it('removes a file the sheet crosses out', async () => {
    drawNative()
    browse(new File(['x'], 'a.txt', { type: 'text/plain' }))
    await waitFor(() => expect(sent()?.files).toHaveLength(1))

    intent({ type: 'removeAttachFile', id: sent()?.files[0].id })

    await waitFor(() => expect(sent()?.files).toEqual([]))
  })

  it('offers Retry for a failed upload and sends it again when asked', async () => {
    vi.mocked(uploadChatAttachment).mockRejectedValueOnce(new Error('offline'))
    drawNative()
    browse(new File(['x'], 'a.txt', { type: 'text/plain' }))
    await waitFor(() => expect(sent()?.files[0]).toMatchObject({ status: 'bad', canRetry: true }))

    intent({ type: 'retryAttachFile', id: sent()?.files[0].id })

    await waitFor(() => expect(sent()?.files[0]).toMatchObject({ status: 'done', canRetry: false }))
  })

  it('steps aside for the system picker and returns with what it chose, or when it is dismissed', () => {
    drawNative()
    const photos = screen.getByLabelText('Photos', { selector: 'input' })
    const click = vi.spyOn(photos, 'click')

    intent({ type: 'pickAttachSource', id: 'photos' })
    expect(click).toHaveBeenCalledTimes(1)
    expect(sent()).toMatchObject({ open: false })

    fireEvent(photos, new Event('cancel'))
    expect(sent()).toMatchObject({ open: true })

    intent({ type: 'pickAttachSource', id: 'files' })
    expect(sent()).toMatchObject({ open: false })
    browse(new File(['x'], 'a.txt', { type: 'text/plain' }))
    expect(sent()).toMatchObject({ open: true })
  })

  it('closes the native sheet when the modal goes away', () => {
    const { unmount } = drawNative()
    unmount()
    expect(sent()).toMatchObject({ open: false })
  })
})
