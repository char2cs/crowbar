import { describe, expectTypeOf, it } from 'vitest'
import type { DocumentRef } from '@/lib/api/document/documents'
import type { MarkdownAssetInfo } from '@/features/editor/markdown/plate/asset/markdown-asset-info'

describe('MarkdownAssetInfo', () => {
  it('is either a document or a workspace resolver', () => {
    expectTypeOf<{ doc: DocumentRef }>().toExtend<MarkdownAssetInfo>()
    expectTypeOf<{
      wsId: string
      resolve: (src: string, signal?: AbortSignal) => Promise<string | null>
    }>().toExtend<MarkdownAssetInfo>()
  })
})
