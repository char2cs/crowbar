import { describe, expectTypeOf, it } from 'vitest'
import type { OpenDocumentOptions } from '@/features/editor/documents/open/open-document-options'
import type { RevealTarget } from '@/features/editor/lib/buffer/reveal-target'
import type { DocumentTarget } from '@/lib/api/document/documents'

describe('RevealTarget', () => {
  it('needs a document and shares pane and refusal options with opening', () => {
    expectTypeOf<RevealTarget['doc']>().toEqualTypeOf<DocumentTarget>()
    expectTypeOf<RevealTarget['paneId']>().toEqualTypeOf<OpenDocumentOptions['paneId']>()
    expectTypeOf<RevealTarget['onRefused']>().toEqualTypeOf<OpenDocumentOptions['onRefused']>()
  })

  it('carries an optional zero-based position', () => {
    expectTypeOf<RevealTarget['position']>().toEqualTypeOf<
      { line: number; character: number } | undefined
    >()
  })
})
