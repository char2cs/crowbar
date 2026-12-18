'use client'

import { useEffect, useState } from 'react'
import type { TLinkElement } from 'platejs'
import { PlateElement, type PlateElementProps, useComposedRef } from 'platejs/react'
import { LinkElement } from '@/components/ui/link-element'
import { FileExplorerIcon } from '@/features/file-explorer/components/file-explorer-icon'
import { useMarkdownAsset } from '@/features/editor/markdown/plate/markdown-asset'
import { useHostResolved } from '@/lib/host-resolve'
import { handleMarkdownAnchorClick } from '@/lib/markdown-link'
import { cn } from '@/lib/class-names'
import {
  AttachmentControls,
  AttachmentDropLine,
  useAttachmentDraggable,
} from '@/features/agent/composer/plate/attachment-drag-handle'
import {
  chatAttachmentUrl,
  fetchChatAttachmentMetadata,
  parseChatAttachmentRef,
} from './chat-asset-resolver'
import { chatFileHref, openChatFileLink } from './chat-file-link'
import { ATTACHMENT_BOX_CLASS } from './attachment-box'

const UNITS = ['KB', 'MB', 'GB', 'TB']

export function formatAttachmentSize(bytes: number | null): string | null {
  if (bytes === null || !Number.isFinite(bytes) || bytes < 0) return null
  if (bytes < 1024) return `${bytes} bytes`
  let value = bytes / 1024
  let unitIndex = 0
  while (value >= 1024 && unitIndex < UNITS.length - 1) {
    value /= 1024
    unitIndex += 1
  }
  return `${value.toFixed(value >= 10 ? 1 : 2)} ${UNITS[unitIndex]}`
}

function useChatAttachmentCardMeta(
  wsId: string,
  attachmentRef: string,
): { href: string | null; sizeLabel: string | null } {
  const [size, setSize] = useState<number | null>(null)
  const hostResolved = useHostResolved({ wsId })

  useEffect(() => {
    if (!hostResolved) return
    let cancelled = false
    void fetchChatAttachmentMetadata(wsId, attachmentRef).then((meta) => {
      if (!cancelled) setSize(meta?.size ?? null)
    })
    return () => {
      cancelled = true
    }
  }, [wsId, attachmentRef, hostResolved])

  return {
    href: hostResolved ? chatAttachmentUrl(wsId, attachmentRef) : null,
    sizeLabel: formatAttachmentSize(size),
  }
}

type FileCardProps = PlateElementProps<TLinkElement> & {
  wsId: string
  attachmentRef: string
  filename: string
}

function FileCardAnchor({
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
      attributes={{
        ...props.attributes,
        href: href ?? undefined,
        onClick: (e) => handleMarkdownAnchorClick(e, href, wsId),
        onMouseOver: (e) => e.stopPropagation(),
      }}
    >
      <FileExplorerIcon fileName={filename} size={28} className="shrink-0" />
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

function ChatAttachmentFileCard(props: FileCardProps) {
  const { isDragging, nodeRef, handleProps, dropLine, remove } = useAttachmentDraggable(
    props.element,
  )
  return (
    <span className="group/attachment relative inline-flex align-middle">
      <AttachmentControls handleProps={handleProps} onDelete={remove} />
      <AttachmentDropLine line={dropLine} />
      <FileCardAnchor
        {...props}
        ref={useComposedRef(props.ref, nodeRef)}
        editable
        className={isDragging ? 'opacity-50' : undefined}
      />
    </span>
  )
}

function useChatWorkspace(): string | null {
  const asset = useMarkdownAsset()
  return asset && 'wsId' in asset ? asset.wsId : null
}

function cardTarget(element: TLinkElement, wsId: string | null) {
  const parsed = parseChatAttachmentRef(element.url)
  if (!parsed || wsId === null) return null
  return { wsId, attachmentRef: element.url, filename: parsed.filename }
}

function ChatFileLink({
  wsId,
  ...props
}: PlateElementProps<TLinkElement> & { wsId: string | null }) {
  const fileLink =
    wsId === null
      ? undefined
      : {
          href: chatFileHref(props.element.url),
          open: (href: string) => openChatFileLink(href, wsId),
        }
  return <LinkElement {...props} fileLink={fileLink} />
}

export function ChatLinkElement(props: PlateElementProps<TLinkElement>) {
  const wsId = useChatWorkspace()
  const card = cardTarget(props.element, wsId)
  if (!card) return <ChatFileLink {...props} wsId={wsId} />
  return <ChatAttachmentFileCard {...props} {...card} />
}

export function ChatLinkElementStatic(props: PlateElementProps<TLinkElement>) {
  const wsId = useChatWorkspace()
  const card = cardTarget(props.element, wsId)
  if (!card) return <ChatFileLink {...props} wsId={wsId} />
  return <FileCardAnchor {...props} {...card} />
}
