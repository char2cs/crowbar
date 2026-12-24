import { vi } from 'vitest'

export type ClipboardItemStub = { type: string; kind: string; getAsFile: () => File | null }
export type PasteEventStub = {
  clipboardData: {
    getData: (type: string) => string
    items: ClipboardItemStub[]
    files: File[]
  } | null
  preventDefault: () => void
}
export function pasteEvent(text: string, items: ClipboardItemStub[] = [], files: File[] = []) {
  const preventDefault = vi.fn()
  const event: PasteEventStub = {
    clipboardData: { getData: () => text, items, files },
    preventDefault,
  }
  return { event, preventDefault }
}

export function imageItem(file: File | null): ClipboardItemStub {
  return { type: 'image/png', kind: 'file', getAsFile: () => file }
}

export function imageClipboard(file: File) {
  return {
    items: [{ type: 'image/png', kind: 'file', getAsFile: () => file }],
    files: [] as File[],
    getData: () => '',
  }
}

export const UPLOADED_PASTED_IMAGE = {
  ref: 'chats/c1/attachments/x-pasted-image.png',
  filename: 'pasted-image.png',
  size: 10,
  contentType: 'image/png',
}

export function deferredUpload() {
  let resolve!: (value: typeof UPLOADED_PASTED_IMAGE) => void
  const promise = new Promise<typeof UPLOADED_PASTED_IMAGE>((done) => {
    resolve = done
  })
  return { promise, resolve }
}
