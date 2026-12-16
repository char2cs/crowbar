import { beforeEach, describe, expect, it } from 'vitest'
import { putEntities, resetEntities, workspaceDTO } from '@/__tests__/__fixtures__/sidebar-entities'
import { calculateDisplayNames } from '@/features/tabs/utils/path-shortener'
import type { EditorContent } from '@/features/panes/types/editor-content'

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
  it('shows a lone file by its name', () => {
    expect(labels(tab('1', 'ws-a', 'src/pricing.ts'))).toEqual(['pricing.ts'])
  })

  it('tells same-named files apart by the parent directory that differs', () => {
    expect(labels(tab('1', 'ws-a', 'src/pricing.ts'), tab('2', 'ws-a', 'lib/pricing.ts'))).toEqual([
      '../src/pricing.ts',
      '../lib/pricing.ts',
    ])
  })

  it('tells the same path in two workspaces apart by workspace', () => {
    expect(labels(tab('1', 'ws-a', 'src/pricing.ts'), tab('2', 'ws-b', 'src/pricing.ts'))).toEqual([
      'pricing.ts (ws-a)',
      'pricing.ts (ws-b)',
    ])
  })

  it('names a workspace twin by its branch, not its id', () => {
    resetEntities()
    putEntities('workspace', [
      workspaceDTO({ id: 'ws_01H', branch: 'feat/pricing' }),
      workspaceDTO({ id: 'ws_02J', branch: '', localPath: '/trees/pricing-fix' }),
    ])
    expect(
      labels(tab('1', 'ws_01H', 'src/pricing.ts'), tab('2', 'ws_02J', 'src/pricing.ts')),
    ).toEqual(['pricing.ts (feat/pricing)', 'pricing.ts (pricing-fix)'])
  })

  it('names only the workspace twins when a third file differs by directory', () => {
    expect(
      labels(
        tab('1', 'ws-a', 'src/pricing.ts'),
        tab('2', 'ws-b', 'src/pricing.ts'),
        tab('3', 'ws-a', 'lib/pricing.ts'),
      ),
    ).toEqual(['../src/pricing.ts (ws-a)', '../src/pricing.ts (ws-b)', '../lib/pricing.ts'])
  })
})
