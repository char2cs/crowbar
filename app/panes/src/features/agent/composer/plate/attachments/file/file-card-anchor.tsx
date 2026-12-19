'use client'

import { useEffect, useState } from 'react'
import { PlateElement, type PlateElementProps } from 'platejs/react'
import { FileExplorerIcon } from '@/features/file-explorer/components/file-explorer-icon'
<<<<<<< HEAD:app/panes/src/features/agent/composer/plate/attachments/file-card-anchor.tsx
import { useHostResolved } from '@/lib/host/host-resolve'
import { handleMarkdownAnchorClick } from '@/lib/file/markdown-link'
import { cn } from '@/lib/styling/class-names'
import { formatAttachmentSize } from './attachment-size'
import { ATTACHMENT_BOX_CLASS } from './attachment-box'
import { chatAttachmentUrl, fetchChatAttachmentMetadata } from './chat-asset-resolver'
import type { FileCardProps } from './file-card-props'
=======
import { useHostResolved } from '@/lib/host/host-resolve'
import { handleMarkdownAnchorClick } from '@/lib/file/markdown-link'
import { cn } from '@/lib/styling/class-names'
import { formatAttachmentSize } from '@/features/agent/composer/plate/attachments/attachment-size'
import { ATTACHMENT_BOX_CLASS } from '@/features/agent/composer/plate/attachments/attachment-box'
import { chatAttachmentUrl, fetchChatAttachmentMetadata } from '@/features/agent/composer/plate/attachments/image/chat-asset-resolver'
import type { FileCardProps } from '@/features/agent/composer/plate/attachments/file/file-card-props'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/plate/attachments/file/file-card-anchor.tsx

const FILE_ICON_SIZE = 28

function watchSize(wsId: string, attachmentRef: string, onSize: (size: number | null) => void) {
  let cancelled = false
  void fetchChatAttachmentMetadata(wsId, attachmentRef).then((meta) => {
    if (!cancelled) onSize(meta?.size ?? null)
  })
  return () => {
    cancelled = true
  }
}

function useChatAttachmentCardMeta(
  wsId: string,
  attachmentRef: string,
): { href: string | null; sizeLabel: string | null } {
  const [size, setSize] = useState<number | null>(null)
  const hostResolved = useHostResolved({ wsId })

  useEffect(() => {
    if (!hostResolved) return
    return watchSize(wsId, attachmentRef, setSize)
  }, [wsId, attachmentRef, hostResolved])

  return {
    href: hostResolved ? chatAttachmentUrl(wsId, attachmentRef) : null,
    sizeLabel: formatAttachmentSize(size),
  }
}

function anchorAttributes(
  base: PlateElementProps['attributes'],
  href: string | null,
  wsId: string,
): PlateElementProps['attributes'] {
  return {
    ...base,
    href: href ?? undefined,
    onClick: (e: MouseEvent) => handleMarkdownAnchorClick(e, href, wsId),
    onMouseOver: (e: MouseEvent) => e.stopPropagation(),
  }
}

export function FileCardAnchor({
  wsId,
  attachmentRef,
  filename,
  editable = false,
  className,
  ...props
}: FileCardProps & { editable?: boolean; className?: string }) {
  const { href, sizeLabel } = useChatAttachmentCardMeta(wsId, attachmentRef)
  return (
    <PlateElement
      {...props}
      as="a"
      className={cn('chat-attachment-file-card', ATTACHMENT_BOX_CLASS, className)}
      attributes={anchorAttributes(props.attributes, href, wsId)}
    >
      <FileExplorerIcon fileName={filename} size={FILE_ICON_SIZE} className="shrink-0" />
      <span
        contentEditable={editable ? false : undefined}
        className="line-clamp-2 w-full shrink-0 break-words px-1 font-medium text-foreground text-xs"
      >
        {props.children}
      </span>
      {sizeLabel && <span className="text-[11px] text-muted-foreground">{sizeLabel}</span>}
    </PlateElement>
  )
}
