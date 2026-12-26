import { describe, it, expect } from 'vitest'
import { tabAriaLabel } from '@/features/tabs/components/tab/tab-aria-label'
import type { PaneContent } from '@/features/panes/types/content/pane-content'

const editor = {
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
} as const satisfies PaneContent

describe('tabAriaLabel', () => {
  it.each([
    ['a plain editor', editor, 'bar.ts'],
    ['a dirty editor', { ...editor, isDirty: true }, 'bar.ts (unsaved)'],
    ['a pinned editor', { ...editor, isPinned: true }, 'bar.ts (pinned)'],
    ['a preview editor', { ...editor, isPreview: true }, 'bar.ts (preview)'],
    [
      'every state at once',
      { ...editor, isDirty: true, isPinned: true, isPreview: true },
      'bar.ts (unsaved) (pinned) (preview)',
    ],
  ])('labels %s', (_name, buffer, expected) => {
    expect(tabAriaLabel(buffer)).toBe(expected)
  })
})
