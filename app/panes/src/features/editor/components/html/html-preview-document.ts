import type { DocumentRef } from '@/lib/api/document/documents'
import {
  isSelfLoading,
  mimeForPath,
  textFromDataUrl,
  toDataUrl,
} from '@/features/editor/lib/buffer/asset-data-url'
import { siblingRef } from '@/features/editor/documents/registry/document-ref'

type Inlined = { url: string } | { css: string }

const TAG_PATTERN = /<([a-z][a-z0-9-]*)\b[^>]*>/gi
const URL_ATTRIBUTE_PATTERN = /\b(src|href|poster)=(?:"([^"]*)"|'([^']*)'|([^\s"'=<>`]+))/gi
const SRCSET_ATTRIBUTE_PATTERN = /\bsrcset=(?:"([^"]*)"|'([^']*)'|([^\s"'=<>`]+))/gi
const STYLESHEET_REL_PATTERN = /\brel=(["']?)stylesheet\1(?=[\s/>])/i
const MEDIA_ATTRIBUTE_PATTERN = /\bmedia=(?:"[^"]*"|'[^']*'|[^\s"'=<>`]+)/i
const SRCDOC_ATTRIBUTE_PATTERN = /\ssrcdoc(?=[\s=/>])/i

function escapeHtmlAttribute(value: string): string {
  return value.replace(/&/g, '&amp;').replace(/"/g, '&quot;')
}

const SRCDOC_ENTITIES: Record<string, string> = {
  '&': '&amp;',
  '"': '&quot;',
  '<': '&lt;',
  '>': '&gt;',
}

function escapeSrcdoc(text: string): string {
  return text.replace(/[&"<>]/g, (char) => SRCDOC_ENTITIES[char] ?? char)
}

function isResourceAttribute(tag: string, attribute: string): boolean {
  return attribute.toLowerCase() !== 'href' || tag.toLowerCase() === 'link'
}

function frameSrcdoc(tagSource: string, tag: string, attribute: string, url: string) {
  const isFrameSrc = tag.toLowerCase() === 'iframe' && attribute.toLowerCase() === 'src'
  if (!isFrameSrc || SRCDOC_ATTRIBUTE_PATTERN.test(tagSource)) return null
  const text = textFromDataUrl(url)
  return text === null ? null : `srcdoc="${escapeSrcdoc(text)}"`
}

function srcsetUrls(value: string): string[] {
  return value
    .split(',')
    .map((candidate) => candidate.trim().split(/\s+/)[0] ?? '')
    .filter(Boolean)
}

function urlAttributeReferences(tagSource: string, tag: string): string[] {
  return [...tagSource.matchAll(URL_ATTRIBUTE_PATTERN)].flatMap(
    ([, attribute = '', dq, sq, uq]) => {
      const value = dq ?? sq ?? uq ?? ''
      return isResourceAttribute(tag, attribute) && !isSelfLoading(value) ? [value] : []
    },
  )
}

function srcsetReferences(tagSource: string): string[] {
  return [...tagSource.matchAll(SRCSET_ATTRIBUTE_PATTERN)].flatMap(([, dq, sq, uq]) =>
    srcsetUrls(dq ?? sq ?? uq ?? '').filter((url) => !isSelfLoading(url)),
  )
}

function collectLocalReferences(html: string): Set<string> {
  const references = [...html.matchAll(TAG_PATTERN)].flatMap(([tagSource, tag = '']) => [
    ...urlAttributeReferences(tagSource, tag),
    ...srcsetReferences(tagSource),
  ])
  return new Set(references)
}

function inlineStylesheet(
  tag: string,
  tagSource: string,
  resolved: Map<string, Inlined>,
): string | null {
  if (tag.toLowerCase() !== 'link' || !STYLESHEET_REL_PATTERN.test(tagSource)) return null
  for (const [, attribute = '', dq, sq, uq] of tagSource.matchAll(URL_ATTRIBUTE_PATTERN)) {
    const inlined = attribute.toLowerCase() === 'href' ? resolved.get(dq ?? sq ?? uq ?? '') : null
    if (!inlined || !('css' in inlined)) continue
    const media = MEDIA_ATTRIBUTE_PATTERN.exec(tagSource)?.[0]
    const css = inlined.css.replace(/<\/style/gi, '<\\/style')
    return `<style${media ? ` ${media}` : ''}>${css}</style>`
  }
  return null
}

function resolvedUrl(resolved: Map<string, Inlined>, value: string): string | undefined {
  const inlined = resolved.get(value)
  return inlined && 'url' in inlined ? inlined.url : undefined
}

interface TagContext {
  tagSource: string
  tag: string
  resolved: Map<string, Inlined>
}

function rewriteUrlAttribute(
  match: string,
  attribute: string,
  value: string,
  tagContext: TagContext,
) {
  const { tagSource, tag, resolved } = tagContext
  const url = isResourceAttribute(tag, attribute) ? resolvedUrl(resolved, value) : undefined
  if (!url) return match
  return frameSrcdoc(tagSource, tag, attribute, url) ?? `${attribute}="${escapeHtmlAttribute(url)}"`
}

function rewriteSrcsetCandidate(candidate: string, resolved: Map<string, Inlined>): string {
  const [url = '', ...descriptors] = candidate.trim().split(/\s+/)
  return [resolvedUrl(resolved, url) ?? url, ...descriptors].join(' ')
}

function rewriteSrcset(match: string, value: string, resolved: Map<string, Inlined>): string {
  const rewritten = value
    .split(',')
    .map((candidate) => rewriteSrcsetCandidate(candidate, resolved))
    .join(', ')
  return rewritten === value ? match : `srcset="${escapeHtmlAttribute(rewritten)}"`
}

function rewriteTag(tagSource: string, tag: string, resolved: Map<string, Inlined>): string {
  const style = inlineStylesheet(tag, tagSource, resolved)
  if (style) return style
  const tagContext = { tagSource, tag, resolved }
  return tagSource
    .replace(
      URL_ATTRIBUTE_PATTERN,
      (match, attribute: string, dq?: string, sq?: string, uq?: string) =>
        rewriteUrlAttribute(match, attribute, dq ?? sq ?? uq ?? '', tagContext),
    )
    .replace(SRCSET_ATTRIBUTE_PATTERN, (match, dq?: string, sq?: string, uq?: string) =>
      rewriteSrcset(match, dq ?? sq ?? uq ?? '', resolved),
    )
}

function rewriteTags(html: string, resolved: Map<string, Inlined>): string {
  return html.replace(TAG_PATTERN, (tagSource: string, tag: string) =>
    rewriteTag(tagSource, tag, resolved),
  )
}

async function loadInto(
  resolved: Map<string, Inlined>,
  reference: string,
  load: (reference: string) => Promise<Inlined | null>,
): Promise<void> {
  try {
    const inlined = await load(reference)
    if (inlined) resolved.set(reference, inlined)
  } catch {
    return
  }
}

async function inlineReferences(
  html: string,
  load: (reference: string) => Promise<Inlined | null>,
): Promise<string> {
  const references = [...collectLocalReferences(html)]
  const resolved = new Map<string, Inlined>()
  await Promise.all(references.map((reference) => loadInto(resolved, reference, load)))
  return resolved.size === 0 ? html : rewriteTags(html, resolved)
}

export function buildHtmlPreviewDocument(
  html: string,
  loadAsset: (reference: string) => Promise<string | null>,
): Promise<string> {
  return inlineReferences(html, async (reference) => {
    const url = await loadAsset(reference)
    return url === null ? null : { url }
  })
}

const HOST_PREVIEW_POLICY = "default-src 'none'; style-src 'unsafe-inline'; img-src data:"
const DOCTYPE_PATTERN = /^\s*<!doctype[^>]*>/i

function withHostPreviewPolicy(html: string): string {
  const meta = `<meta http-equiv="Content-Security-Policy" content="${HOST_PREVIEW_POLICY}">`
  const doctype = DOCTYPE_PATTERN.exec(html)?.[0] ?? ''
  return doctype + meta + html.slice(doctype.length)
}

function subtreeRef(doc: DocumentRef, reference: string): DocumentRef | null {
  const ref = siblingRef(doc, reference)
  const dir = doc.path.slice(0, doc.path.lastIndexOf('/') + 1)
  return ref.path.startsWith(dir) ? ref : null
}

export async function buildHostPreviewDocument(
  html: string,
  doc: DocumentRef,
  read: (ref: DocumentRef) => Promise<string>,
): Promise<string> {
  const load = async (reference: string): Promise<Inlined | null> => {
    const ref = subtreeRef(doc, reference)
    const mime = ref ? mimeForPath(ref.path) : null
    if (!ref || !mime) return null
    if (mime === 'text/css') return { css: await read(ref) }
    return mime.startsWith('image/') ? { url: toDataUrl(mime, await read(ref)) } : null
  }
  return withHostPreviewPolicy(await inlineReferences(html, load))
}
