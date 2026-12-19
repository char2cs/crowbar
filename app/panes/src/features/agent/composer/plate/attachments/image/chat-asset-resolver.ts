import { chatBase } from '@/features/agent/api/chat/agent-chat-reads'
import { apiUrl } from '@/lib/api/fetch'
<<<<<<< HEAD:app/panes/src/features/agent/composer/plate/attachments/chat-asset-resolver.ts
import type { ChatAttachmentMetadata } from '@/features/agent/composer/plate/attachments/file/chat-attachment-metadata'
import type { ParsedChatAttachmentRef } from '@/features/agent/composer/plate/attachments/file/parsed-chat-attachment-ref'
import type { MarkdownAssetInfo } from '@/features/editor/markdown/plate/asset/markdown-asset-info'
=======
import type { ChatAttachmentMetadata } from '@/features/agent/composer/plate/attachments/file/chat-attachment-metadata'
import type { ParsedChatAttachmentRef } from '@/features/agent/composer/plate/attachments/file/parsed-chat-attachment-ref'
import type { MarkdownAssetInfo } from '@/features/editor/markdown/plate/asset/markdown-asset-info'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/plate/attachments/image/chat-asset-resolver.ts

const ABORT_EVENT = 'abort'
const REF_PATTERN = /^chats\/([^/]+)\/attachments\/(.+)$/

export function parseChatAttachmentRef(ref: string): ParsedChatAttachmentRef | null {
  const match = REF_PATTERN.exec(ref)
  if (!match) return null
  const [, chatId, filename] = match
  return { chatId, filename }
}

export function chatAttachmentUrl(wsId: string, ref: string): string | null {
  const parsed = parseChatAttachmentRef(ref)
  if (!parsed) return null
  try {
    return apiUrl(
      `${chatBase(wsId)}/${encodeURIComponent(parsed.chatId)}` +
        `/attachments/${encodeURIComponent(parsed.filename)}`,
    )
  } catch {
    return null
  }
}

interface Settle {
  resolve: (url: string) => void
  reject: (reason: unknown) => void
}

function readInto(blob: Blob, signal: AbortSignal | undefined, settle: Settle) {
  if (signal?.aborted) return settle.reject(signal.reason)
  const reader = new FileReader()
  const onAbort = () => {
    reader.abort()
    settle.reject(signal?.reason)
  }
  const done = () => signal?.removeEventListener(ABORT_EVENT, onAbort)
  signal?.addEventListener(ABORT_EVENT, onAbort, { once: true })
  reader.onload = () => {
    done()
    settle.resolve(String(reader.result))
  }
  reader.onerror = () => {
    done()
    settle.reject(reader.error ?? new Error('failed to read blob'))
  }
  reader.readAsDataURL(blob)
}

function blobToDataUrl(blob: Blob, signal?: AbortSignal): Promise<string> {
  return new Promise((resolve, reject) => readInto(blob, signal, { resolve, reject }))
}

async function fetchChatAttachmentDataUrl(
  wsId: string,
  ref: string,
  signal?: AbortSignal,
): Promise<string | null> {
  const url = chatAttachmentUrl(wsId, ref)
  if (!url) return null
  try {
    const response = await fetch(url, { signal })
    if (!response.ok) return null
    return await blobToDataUrl(await response.blob(), signal)
  } catch {
    return null
  }
}

export async function fetchChatAttachmentMetadata(
  wsId: string,
  ref: string,
): Promise<ChatAttachmentMetadata | null> {
  const parsed = parseChatAttachmentRef(ref)
  const url = chatAttachmentUrl(wsId, ref)
  if (!parsed || !url) return null
  try {
    const response = await fetch(url, { method: 'HEAD' })
    if (!response.ok) return { filename: parsed.filename, size: null }
    const len = response.headers.get('content-length')
    return { filename: parsed.filename, size: len ? Number(len) : null }
  } catch {
    return { filename: parsed.filename, size: null }
  }
}

export function chatMarkdownAssetInfo(wsId: string): MarkdownAssetInfo {
  return {
    wsId,
    resolve: (src, signal) => fetchChatAttachmentDataUrl(wsId, src, signal),
  }
}
