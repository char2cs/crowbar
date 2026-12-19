import type { TLinkElement } from 'platejs'
import { useMarkdownAsset } from '@/features/editor/markdown/plate/asset/markdown-asset'
import { parseChatAttachmentRef } from '@/features/agent/composer/plate/attachments/image/chat-asset-resolver'
import {
  chatFileHref,
  openChatFileLink,
} from '@/features/agent/composer/plate/attachments/link/chat-file-link'

export function useChatWorkspace(): string | null {
  const asset = useMarkdownAsset()
  return asset && 'wsId' in asset ? asset.wsId : null
}

export function cardTarget(element: TLinkElement, wsId: string | null) {
  const parsed = parseChatAttachmentRef(element.url)
  if (!parsed || wsId === null) return null
  return { wsId, attachmentRef: element.url, filename: parsed.filename }
}

export function fileLinkFor(wsId: string | null, url: string) {
  if (wsId === null) return undefined
  return { href: chatFileHref(url), open: (href: string) => openChatFileLink(href, wsId) }
}
