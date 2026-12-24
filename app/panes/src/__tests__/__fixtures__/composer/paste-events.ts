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
