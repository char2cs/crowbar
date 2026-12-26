import { describe, expectTypeOf, it } from 'vitest'
import type { OpenDocumentOptions } from '@/features/editor/documents/open/open-document-options'
import type { DocumentUnavailable } from '@/features/panes/types/editor/document-unavailable'

describe('OpenDocumentOptions', () => {
  it('has only optional members', () => {
    expectTypeOf<Record<never, never>>().toExtend<OpenDocumentOptions>()
  })

  it('reports refusals with the unavailable reason', () => {
    expectTypeOf<NonNullable<OpenDocumentOptions['onRefused']>>().parameters.toEqualTypeOf<
      [DocumentUnavailable]
    >()
  })
})
