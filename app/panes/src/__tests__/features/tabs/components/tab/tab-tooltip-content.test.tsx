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

const REASON = 'Read-only: this branch is locked'

describe('TabTooltipContent', () => {
  it.each([
    ['the path of an editor tab', editor, null, '/p/bar.ts', true],
    ['the lock reason on a read-only tab', editor, REASON, REASON, true],
    ['no lock reason on a writable tab', editor, null, REASON, false],
  ])('shows %s', (_name, buffer, reason, text, shown) => {
    render(<TabTooltipContent buffer={buffer} displayName="bar.ts" readOnlyReason={reason} />)
    expect(screen.getByText('bar.ts')).toBeInTheDocument()
    expect(screen.queryByText(text) !== null).toBe(shown)
  })
})
