import { beforeEach, describe, expect, it } from 'vitest'
import { useFileTreeStore } from '@/features/file-explorer/stores/file-explorer-tree-store'

type TreeStore = ReturnType<typeof useFileTreeStore.getState>

describe('useFileTreeStore expanded-path scoping', () => {
  beforeEach(() => {
    useFileTreeStore.setState({ expandedPathsByWorkspace: {}, selectedFiles: new Set() })
  })

  it.each([
    {
      name: 'expanding a folder in one workspace',
      run: (store: TreeStore) => store.toggleFolder('ws-a', 'src'),
      expanded: [
        ['ws-a', 'src', true],
        ['ws-b', 'src', false],
      ],
    },
    {
      name: 'collapsing in one workspace',
      run: (store: TreeStore) => {
        store.toggleFolder('ws-a', 'src')
        store.toggleFolder('ws-b', 'src')
        store.toggleFolder('ws-a', 'src')
      },
      expanded: [
        ['ws-a', 'src', false],
        ['ws-b', 'src', true],
      ],
    },
    {
      name: 'collapseAll',
      run: (store: TreeStore) => {
        store.toggleFolder('ws-a', 'src')
        store.toggleFolder('ws-b', 'src')
        store.collapseAll('ws-a')
      },
      expanded: [
        ['ws-a', 'src', false],
        ['ws-b', 'src', true],
      ],
    },
    {
      name: 'collapsePath',
      run: (store: TreeStore) => {
        store.toggleFolder('ws-a', 'src/lib')
        store.toggleFolder('ws-b', 'src/lib')
        store.collapsePath('ws-a', 'src')
      },
      expanded: [
        ['ws-a', 'src/lib', false],
        ['ws-b', 'src/lib', true],
      ],
    },
    {
      name: 'expandAll',
      run: (store: TreeStore) =>
        store.expandAll('ws-a', [{ name: 'src', path: 'src', isDir: true, children: [] }]),
      expanded: [
        ['ws-a', 'src', true],
        ['ws-b', 'src', false],
      ],
    },
    {
      name: 'expandToPath',
      run: (store: TreeStore) => store.expandToPath('ws-a', 'src/lib/util.ts'),
      expanded: [
        ['ws-a', 'src', true],
        ['ws-a', 'src/lib', true],
        ['ws-b', 'src', false],
      ],
    },
  ])('$name only affects the named workspace', ({ run, expanded }) => {
    run(useFileTreeStore.getState())

    for (const [wsId, path, expected] of expanded) {
      expect(useFileTreeStore.getState().isExpanded(wsId as string, path as string)).toBe(expected)
    }
  })

  it('setExpandedPaths/getExpandedPaths round-trip per workspace', () => {
    useFileTreeStore.getState().setExpandedPaths('ws-a', new Set(['src', 'src/lib']))

    expect([...useFileTreeStore.getState().getExpandedPaths('ws-a')].sort()).toEqual([
      'src',
      'src/lib',
    ])
    expect(useFileTreeStore.getState().getExpandedPaths('ws-b').size).toBe(0)
  })

  it('getExpandedPaths returns a stable empty reference for an untouched workspace', () => {
    const first = useFileTreeStore.getState().getExpandedPaths('ws-never-touched')
    const second = useFileTreeStore.getState().getExpandedPaths('ws-never-touched')
    expect(first).toBe(second)
  })
})
