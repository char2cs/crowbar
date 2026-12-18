import { createContext, useContext } from 'react'
import { readDocument } from '@/lib/api/document/documents'
import type { MarkdownAssetInfo } from '@/features/editor/markdown/plate/asset/markdown-asset-info'
import { siblingRef } from '@/features/editor/documents/registry/document-ref'
import {
  isImagePath,
  isSelfLoading,
  mimeForPath,
  toDataUrl,
} from '@/features/editor/lib/buffer/asset-data-url'

export const MarkdownAssetContext = createContext<MarkdownAssetInfo | null>(null)

export function useMarkdownAsset(): MarkdownAssetInfo | null {
  return useContext(MarkdownAssetContext)
}

export async function loadLocalImage(
  asset: MarkdownAssetInfo | null,
  src: string,
  signal?: AbortSignal,
): Promise<string | null> {
  if (!asset || !src) return null
  if (isSelfLoading(src)) return null
  if ('resolve' in asset) return asset.resolve(src, signal)
  const ref = siblingRef(asset.doc, src)
  const mime = mimeForPath(ref.path)
  if (!mime || !isImagePath(ref.path)) return null

  try {
    return toDataUrl(mime, (await readDocument(ref)).text)
  } catch {
    return null
  }
}
