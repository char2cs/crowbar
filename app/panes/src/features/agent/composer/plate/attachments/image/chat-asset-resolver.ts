import { chatBase } from '@/features/agent/api/chat/agent-chat-reads'
import { apiUrl } from '@/lib/api/fetch'
import { fetchDataUrl } from '@/lib/api/fetch-data-url'
import type { ChatAttachmentMetadata } from '@/features/agent/composer/plate/attachments/file/chat-attachment-metadata'
import type { ParsedChatAttachmentRef } from '@/features/agent/composer/plate/attachments/file/parsed-chat-attachment-ref'
import type { MarkdownAssetInfo } from '@/features/editor/markdown/asset/markdown-asset-info'

const REF_PATTERN = /^(?:chats|threads)\/([^/]+)\/attachments\/(.+)$/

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

async function fetchChatAttachmentDataUrl(
  wsId: string,
  ref: string,
  signal?: AbortSignal,
): Promise<string | null> {
  const url = chatAttachmentUrl(wsId, ref)
  return url ? fetchDataUrl(url, signal) : null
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
