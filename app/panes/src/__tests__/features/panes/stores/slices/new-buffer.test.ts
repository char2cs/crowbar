import { describe, expect, it } from 'vitest'
import { newBuffer } from '@/features/panes/stores/slices/new-buffer'
import { workspaceRef } from '@/lib/api/documents'
import type { OpenEditorTabSpec } from '@/features/panes/types/open-editor-tab-spec'

const source = workspaceRef('w1', '/docs/a.md')

describe('newBuffer', () => {
  it.each<[string, OpenEditorTabSpec, Record<string, unknown>]>([
    [
      'an editor',
      { type: 'editor', doc: workspaceRef('w1', '/a.ts'), name: 'a.ts', isPreview: true },
      {
        type: 'editor',
        path: '/a.ts',
        name: 'a.ts',
        isDirty: false,
        isVirtual: false,
        isPreview: true,
      },
    ],
    [
      'a branch review',
      { type: 'branchReview', wsId: 'w1', name: 'Review' },
      { type: 'branchReview', wsId: 'w1', path: 'branch-review://w1' },
    ],
    [
      'a terminal with a session',
      { type: 'terminal', sessionId: 's1', workspaceId: 'w1', command: 'ls' },
      {
        type: 'terminal',
        sessionId: 's1',
        path: 'terminal://s1',
        name: 'Terminal 3',
        initialCommand: 'ls',
      },
    ],
    [
      'a browser',
      { type: 'browser', workspaceId: 'w1' },
      { type: 'browser', url: '', path: 'browser://b1' },
    ],
    [
      'a new tab page',
      { type: 'newTabPage', workspaceId: 'w1' },
      { type: 'newTabPage', name: 'New Tab', path: 'new-tab://b1' },
    ],
    [
      'a markdown preview',
      { type: 'markdownPreview', source, name: 'Preview', content: '# a' },
      { type: 'markdownPreview', path: '/docs/a.md:preview', content: '# a', source },
    ],
    [
      'an html preview',
      { type: 'htmlPreview', source, name: 'Preview', content: '<p>' },
      { type: 'htmlPreview', path: '/docs/a.md:preview', content: '<p>', source },
    ],
  ])('builds %s buffer', (_, spec, expected) => {
    expect(newBuffer(spec, 'b1', 'w1', 2)).toMatchObject({
      id: 'b1',
      workspaceId: 'w1',
      isPinned: false,
      ...expected,
    })
  })

  it('names a terminal after the terminals already open', () => {
    const spec: OpenEditorTabSpec = { type: 'terminal', workspaceId: 'w1' }
    expect(newBuffer(spec, 'b1', 'w1', 0)).toMatchObject({ name: 'Terminal 1' })
  })
})
