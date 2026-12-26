import type { DocumentRef } from '@/lib/api/document/documents'

export type MarkdownAssetInfo =
  | { doc: DocumentRef }
  | { wsId: string; resolve: (src: string, signal?: AbortSignal) => Promise<string | null> }
