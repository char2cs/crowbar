import { documentForPath } from '@/features/editor/documents/registry/document-for-path'
import { openPreview } from '@/features/editor/documents/open/open-preview'
import { resolveAssetPath } from '@/features/editor/lib/buffer/asset-data-url'
import { toast } from '@/features/window/stores/notice/toast-store'
import { workspaceRef, type DocumentRef } from '@/lib/api/document/documents'

const LOCATION = /(?:[?#].*|(?::\d+){1,2})$/
const SCHEME = /^[a-z][a-z\d+.-]*:/i

function decoded(path: string): string {
  try {
    return decodeURIComponent(path)
  } catch {
    return path
  }
}

function filePath(href: string): string | null {
  if (/^file:/i.test(href)) return decoded(new URL(href).pathname)
  const path = href.replace(LOCATION, '')
  return path && !SCHEME.test(path) ? decoded(path) : null
}

function chatDocument(href: string, wsId: string): DocumentRef | null {
  const path = filePath(href)
  if (path === null) return null
  if (!path.startsWith('/')) {
    const rel = resolveAssetPath('', path)
    return rel ? workspaceRef(wsId, rel) : null
  }
  const target = documentForPath(path, wsId)
  if (!target || !('absolutePath' in target)) return target
  return { authority: 'host', path: target.absolutePath }
}

export function chatFileHref(url: string): string | undefined {
  return SCHEME.test(url) || url.startsWith('//') ? undefined : url
}

export function openChatFileLink(href: string, wsId: string): void {
  if (href.startsWith('#')) return
  const doc = chatDocument(href, wsId)
  if (!doc) {
    toast.error('Cannot open file', `${href} is outside this chat’s workspace.`)
    return
  }
  openPreview(doc).catch((error: unknown) => {
    console.error('Failed to open file link:', error)
  })
}
