import { describe, expect, it } from 'vitest'
import type { PaneContent } from '@/features/panes/types/content/pane-content'
import { getExplorerTargetPath } from '@/features/file-explorer/lib/menu/explorer-target-path'

const workspacePreview = {
  id: 'preview',
  type: 'markdownPreview',
  path: '/workspace/README.md:preview',
  name: 'README.md (Preview)',
  isPinned: false,
  isPreview: false,
  content: '# Test',
  source: { authority: 'workspace', workspaceId: 'w1', path: '/workspace/README.md' },
  workspaceId: 'w1',
} satisfies PaneContent

const hostEditor = {
  id: 'host',
  type: 'editor',
  authority: 'host',
  path: '/tmp/notes.md',
  name: 'notes.md',
  isDirty: false,
  isVirtual: false,
  isPinned: false,
  isPreview: false,
  workspaceId: '',
} satisfies PaneContent

const hostPreview = {
  id: 'host-preview',
  type: 'markdownPreview',
  path: '/tmp/notes.md:preview',
  name: 'notes.md (Preview)',
  content: '',
  source: { authority: 'host', path: '/tmp/notes.md' },
  isPinned: false,
  isPreview: false,
  workspaceId: '',
} satisfies PaneContent

const terminal = {
  id: 'term',
  type: 'terminal',
  path: 'terminal://t1',
  name: 'Terminal 1',
  sessionId: 't1',
  isPinned: false,
  isPreview: false,
  workspaceId: 'w1',
} satisfies PaneContent

describe('getExplorerTargetPath', () => {
  it.each([
    {
      name: 'the source file of a workspace preview',
      buffer: workspacePreview,
      expected: '/workspace/README.md',
    },
    {
      name: 'no path for a document outside every workspace',
      buffer: hostEditor,
      expected: undefined,
    },
    {
      name: 'no path for the preview of a document outside every workspace',
      buffer: hostPreview,
      expected: undefined,
    },
    { name: 'no path for a non-file buffer', buffer: terminal, expected: undefined },
    { name: 'no path without a buffer', buffer: null, expected: undefined },
  ])('gives $name', ({ buffer, expected }) => {
    expect(getExplorerTargetPath(buffer)).toBe(expected)
  })
})
