import './styles.css'
import { useMemo, useRef, type MouseEvent, type RefObject, type WheelEvent } from 'react'
import { usePreservedScroll } from '@/features/editor/hooks/use-preserved-scroll'
import { exists } from '@/features/file-system/directory/platform'
import { HOST_AUTHORITY, siblingRef } from '@/features/editor/documents/registry/document-ref'
import { openPreview } from '@/features/editor/documents/open/open-preview'
import { workspaceRef, type DocumentRef } from '@/lib/api/document/documents'
import { LinkWorkspaceContext } from '@/lib/markdown/markdown-link'
import { openWorkspaceLink } from '@/lib/workspace/workspace-link'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { logger } from '../lib/logger'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'
import { splitFrontmatter } from './plate/source/markdown-frontmatter'

const LOG_SCOPE = 'MarkdownPreview'
const EXTERNAL_PREFIXES = ['http://', 'https://', 'mailto:', 'tel:', '//']

async function openLinkedDocument(source: DocumentRef, href: string): Promise<void> {
  const target = siblingRef(source, href)
  if (target.authority === HOST_AUTHORITY) return openPreview(target)
  const { workspaceId, path } = target
  if (await exists(workspaceId, path)) return openPreview(target)
  const withExtension = `${path}.md`
  const canAppendExtension = !path.endsWith('.md') && (await exists(workspaceId, withExtension))
  if (canAppendExtension) return openPreview(workspaceRef(workspaceId, withExtension))
  logger.warn(LOG_SCOPE, `File not found: ${path}`)
}

function slugify(text: string): string {
  return text
    .trim()
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\s-]/gu, '')
    .replace(/\s+/g, '-')
}

function findAnchorTarget(root: HTMLElement | null, id: string): Element | null {
  if (!root) return null
  const byId = root.querySelector(`#${CSS.escape(id)}`)
  if (byId) return byId
  const wanted = decodeURIComponent(id).toLowerCase()
  for (const heading of root.querySelectorAll('h1, h2, h3, h4, h5, h6')) {
    if (slugify(heading.textContent ?? '') === wanted) return heading
  }
  return null
}

const SMOOTH_SCROLL: ScrollIntoViewOptions = { behavior: 'smooth' }

function scrollToAnchor(root: HTMLElement | null, id: string): void {
  findAnchorTarget(root, id)?.scrollIntoView(SMOOTH_SCROLL)
}

function isExternalLink(href: string): boolean {
  return EXTERNAL_PREFIXES.some((prefix) => href.startsWith(prefix))
}

async function openExternal(href: string, workspaceId: string | null): Promise<void> {
  try {
    await openWorkspaceLink(href, workspaceId)
  } catch (error) {
    logger.error(LOG_SCOPE, 'Failed to open external link:', error)
  }
}

async function openRelative(sourceDoc: DocumentRef, href: string): Promise<void> {
  try {
    await openLinkedDocument(sourceDoc, href)
  } catch (error) {
    logger.error(LOG_SCOPE, 'Failed to handle link:', error)
  }
}

interface LinkContext {
  container: RefObject<HTMLDivElement | null>
  sourceDoc: DocumentRef | null
  workspaceId: string | null
}

async function followLink(event: MouseEvent<HTMLDivElement>, ctx: LinkContext): Promise<void> {
  const link = (event.target as HTMLElement).closest('a')
  if (!link) return

  const href = link.getAttribute('href') ?? link.getAttribute('data-slate-url')
  if (!href) return

  event.preventDefault()
  event.stopPropagation()

  if (href.startsWith('#')) return scrollToAnchor(ctx.container.current, href.substring(1))
  if (isExternalLink(href)) return openExternal(href, ctx.workspaceId)
  if (ctx.sourceDoc) await openRelative(ctx.sourceDoc, href)
}

function scrollOnWheel(container: HTMLDivElement | null, event: WheelEvent<HTMLDivElement>): void {
  if (!container) return
  const canScroll = container.scrollHeight > container.clientHeight
  if (!canScroll || event.deltaY === 0) return

  container.scrollTop += event.deltaY
  event.preventDefault()
}

export function MarkdownPreviewView({
  doc: sourceDoc,
  content: sourceContent,
  scrollKey,
}: {
  doc: DocumentRef | null
  content: string
  scrollKey: string | null
}) {
  const sourceWorkspaceId = sourceDoc?.authority === 'workspace' ? sourceDoc.workspaceId : null
  const fontSize = useSettingsStore((state) => state.settings.fontSize)
  const uiFontFamily = useSettingsStore((state) => state.settings.uiFontFamily)
  const containerRef = useRef<HTMLDivElement>(null)
  const body = useMemo(() => splitFrontmatter(sourceContent).body, [sourceContent])

  usePreservedScroll(containerRef, { key: scrollKey, isContentReady: body !== '' })

  const linkContext = { container: containerRef, sourceDoc, workspaceId: sourceWorkspaceId }
  const style = { fontSize: `${fontSize}px`, fontFamily: `${uiFontFamily}, sans-serif` }

  return (
    <div
      ref={containerRef}
      role="presentation"
      className="markdown-preview flex h-full justify-center overflow-auto bg-transparent p-6"
      style={style}
      onClick={(event) => void followLink(event, linkContext)}
      onWheelCapture={(event) => scrollOnWheel(containerRef.current, event)}
    >
      <div className="markdown-content w-full max-w-3xl">
        <LinkWorkspaceContext value={sourceWorkspaceId}>
          {body && <MarkdownMessageStatic>{body}</MarkdownMessageStatic>}
        </LinkWorkspaceContext>
      </div>
    </div>
  )
}
