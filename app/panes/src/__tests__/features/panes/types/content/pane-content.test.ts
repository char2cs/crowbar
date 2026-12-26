import { describe, expect, it } from 'vitest'
import {
  hasUnsavedEdits,
  isEditorContent,
  isPersistableContent,
  isVirtualContent,
} from '@/features/panes/types/content/pane-content'
import type { PaneContent } from '@/features/panes/types/content/pane-content'

const base = { id: 'b1', name: 'a', workspaceId: 'ws' }

const file = { ...base, type: 'editor', authority: 'host' }

const terminal = { ...base, type: 'terminal', sessionId: 's' } as PaneContent
const browser = { ...base, type: 'browser', url: 'https://x.test' } as PaneContent
const newTab = { ...base, type: 'newTabPage' } as PaneContent
const preview = { ...base, type: 'markdownPreview', content: '', source: {} } as PaneContent

describe('pane content predicates', () => {
  it.each([
    [
      'clean file',
      { ...file, isDirty: false, isVirtual: false } as PaneContent,
      true,
      true,
      false,
      false,
    ],
    [
      'dirty file',
      { ...file, isDirty: true, isVirtual: false } as PaneContent,
      true,
      true,
      true,
      false,
    ],
    [
      'virtual file',
      { ...file, isDirty: false, isVirtual: true } as PaneContent,
      true,
      false,
      false,
      true,
    ],
    ['terminal', terminal, false, false, false, true],
    ['browser', browser, false, false, false, true],
    ['new tab page', newTab, false, false, false, true],
    ['preview', preview, false, false, false, false],
  ])('%s', (_, content, isEditor, persistable, unsaved, virtual) => {
    expect(isEditorContent(content)).toBe(isEditor)
    expect(isPersistableContent(content)).toBe(persistable)
    expect(hasUnsavedEdits(content)).toBe(unsaved)
    expect(isVirtualContent(content)).toBe(virtual)
  })
})
