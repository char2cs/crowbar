import type { ComponentProps } from 'react'
import { describe, expectTypeOf, it } from 'vitest'
import type { RichMarkdownDocument } from '@/features/editor/markdown/plate/source/rich-markdown-document'
import type { RichMarkdownEditor } from '@/features/editor/markdown/plate/edit/rich-markdown-editor'

describe('RichMarkdownDocument', () => {
  it('is exactly what the rich editor takes as props', () => {
    expectTypeOf<ComponentProps<typeof RichMarkdownEditor>>().toEqualTypeOf<RichMarkdownDocument>()
  })
})
