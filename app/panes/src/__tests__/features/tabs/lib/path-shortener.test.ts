import { beforeEach, describe, expect, it } from 'vitest'
import {
  putEntities,
  resetEntities,
  workspaceDTO,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { calculateDisplayNames } from '@/features/tabs/lib/path-shortener'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'

function tab(id: string, workspaceId: string, path: string): EditorContent {
  return {
    id,
    type: 'editor',
    authority: 'workspace',
    path,
    name: path.split('/').pop() ?? path,
    isDirty: false,
    isVirtual: false,
    isPinned: false,
    isPreview: false,
    workspaceId,
  }
}

function labels(...tabs: EditorContent[]): string[] {
  const names = calculateDisplayNames(tabs)
  return tabs.map((t) => names.get(t.id) ?? '')
}

describe('calculateDisplayNames', () => {
  beforeEach(() => {
    resetEntities()
    putEntities('workspace', [
      workspaceDTO({ id: 'ws_01H', localPath: '/trees/pricing' }),
      workspaceDTO({ id: 'ws_02J', localPath: '/trees/pricing-fix' }),
    ])
  })

  it.each([
    {
      title: 'shows a lone file by its name',
      tabs: [tab('1', 'ws-a', 'src/pricing.ts')],
      expected: ['pricing.ts'],
    },
    {
      title: 'tells same-named files apart by the parent directory that differs',
      tabs: [tab('1', 'ws-a', 'src/pricing.ts'), tab('2', 'ws-a', 'lib/pricing.ts')],
      expected: ['../src/pricing.ts', '../lib/pricing.ts'],
    },
    {
      title: 'tells the same path in two workspaces apart by workspace',
      tabs: [tab('1', 'ws-a', 'src/pricing.ts'), tab('2', 'ws-b', 'src/pricing.ts')],
      expected: ['pricing.ts (ws-a)', 'pricing.ts (ws-b)'],
    },
    {
      title: 'names a workspace twin by its folder, not its id',
      tabs: [tab('1', 'ws_01H', 'src/pricing.ts'), tab('2', 'ws_02J', 'src/pricing.ts')],
      expected: ['pricing.ts (pricing)', 'pricing.ts (pricing-fix)'],
    },
    {
      title: 'names only the workspace twins when a third file differs by directory',
      tabs: [
        tab('1', 'ws-a', 'src/pricing.ts'),
        tab('2', 'ws-b', 'src/pricing.ts'),
        tab('3', 'ws-a', 'lib/pricing.ts'),
      ],
      expected: ['../src/pricing.ts (ws-a)', '../src/pricing.ts (ws-b)', '../lib/pricing.ts'],
    },
  ])('$title', ({ tabs, expected }) => {
    expect(labels(...tabs)).toEqual(expected)
  })
})
