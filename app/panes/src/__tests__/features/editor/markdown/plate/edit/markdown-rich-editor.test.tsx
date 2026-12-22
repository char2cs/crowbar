import { render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { MarkdownRichEditor } from '@/features/editor/markdown/plate/edit/markdown-rich-editor'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'
import { workspaceRef } from '@/lib/api/document/documents'

InputEvent.prototype.getTargetRanges = () => []

const buffer: EditorContent = {
  id: 'b1',
  type: 'editor',
  authority: 'workspace',
  workspaceId: 'ws-1',
  path: 'a.md',
  name: 'a.md',
  isDirty: false,
  isVirtual: false,
}

beforeEach(() => {
  resetWindowPaneStoreForTests()
  windowPaneStore.setState({ buffers: [buffer] })
})

describe('MarkdownRichEditor', () => {
  it('renders the given content for the buffer', () => {
    render(
      <MarkdownRichEditor
        bufferId="b1"
        doc={workspaceRef('ws-1', 'a.md')}
        content={'# Heading\n'}
      />,
    )
    expect(screen.getByText('Heading')).toBeInTheDocument()
  })
})
