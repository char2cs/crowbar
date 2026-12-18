import { render, screen } from '@testing-library/react'
import { describe, it, expect } from 'vitest'
import { TabTooltipContent } from '@/features/tabs/components/tab/tab-tooltip-content'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'

const editor: EditorContent = {
  id: 'b1',
  type: 'editor',
  authority: 'workspace',
  path: '/p/bar.ts',
  name: 'bar.ts',
  isDirty: false,
  isVirtual: false,
  isPinned: false,
  isPreview: false,
  workspaceId: 'w1',
}

describe('TabTooltipContent', () => {
  it.each([
    ['the path of an editor tab', editor, false, '/p/bar.ts', true],
    ['the lock note on a read-only tab', editor, true, 'Read-only: this branch is locked', true],
    ['no lock note on a writable tab', editor, false, 'Read-only: this branch is locked', false],
  ])('shows %s', (_name, buffer, readOnly, text, shown) => {
    render(<TabTooltipContent buffer={buffer} displayName="bar.ts" readOnly={readOnly} />)
    expect(screen.getByText('bar.ts')).toBeInTheDocument()
    expect(screen.queryByText(text) !== null).toBe(shown)
  })
})
