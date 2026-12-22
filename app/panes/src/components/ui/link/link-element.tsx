'use client'

import type { TLinkElement } from 'platejs'
import type { PlateElementProps } from 'platejs/react'

import { getLinkAttributes } from '@platejs/link'
import { PlateElement } from 'platejs/react'

import { cn } from '@/lib/styling/class-names'
import { handleMarkdownAnchorContextMenu } from '@/components/ui/link/link-menu'
import { handleMarkdownAnchorClick, useLinkWorkspace } from '@/lib/markdown/markdown-link'
import { inlineSuggestionVariants } from '@/lib/styling/suggestion'

interface FileLink {
  href: string | undefined
  open: (href: string) => void
}

export function LinkElement({
  fileLink,
  ...props
}: PlateElementProps<TLinkElement> & { fileLink?: FileLink }) {
  const sanitized = getLinkAttributes(props.editor, props.element)
  const linkAttributes = { ...sanitized, href: sanitized.href ?? fileLink?.href }
  const linkWorkspace = useLinkWorkspace()
  const { href } = linkAttributes
  const attributes = {
    ...props.attributes,
    ...linkAttributes,
    onClick: (e: React.MouseEvent<HTMLAnchorElement>) =>
      handleMarkdownAnchorClick(e, href, linkWorkspace, fileLink?.open),
    onContextMenu: (e: React.MouseEvent<HTMLAnchorElement>) =>
      handleMarkdownAnchorContextMenu(e, href, linkWorkspace, fileLink?.open),
    onMouseOver: (e: React.MouseEvent<HTMLAnchorElement>) => e.stopPropagation(),
  }
  const className = cn(
    'font-medium text-primary underline decoration-primary underline-offset-4',
    inlineSuggestionVariants(),
  )

  return (
    <PlateElement {...props} as="a" className={className} attributes={attributes}>
      {props.children}
    </PlateElement>
  )
}
