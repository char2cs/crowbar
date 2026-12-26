import { describe, expectTypeOf, it } from 'vitest'
import type { DocumentRef } from '@/lib/api/document/documents'
import type { OpenDocumentModel } from '@/features/editor/documents/open/open-document-model'

describe('OpenDocumentModel', () => {
  it('takes a ref, the text and an optional saved text', () => {
    expectTypeOf<OpenDocumentModel>().parameters.toEqualTypeOf<
      [DocumentRef, string, (string | undefined)?]
    >()
    expectTypeOf<OpenDocumentModel>().returns.toBeVoid()
  })
})
