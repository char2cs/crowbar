import { describe, expect, it, vi } from 'vitest'
import { buildExplorerMenuItems } from '@/features/file-explorer/lib/menu/explorer-menu-items'
import type { ExplorerMenuContext } from '@/features/file-explorer/lib/menu/explorer-menu-context'

function context(overrides: Partial<ExplorerMenuContext>): ExplorerMenuContext {
  return {
    workspaceId: 'ws-1',
    rootFolderPath: '/repo',
    path: 'api/main.go',
    isDir: false,
    onFileSelect: vi.fn(),
    onDeleteRequested: vi.fn(),
    onStartInlineEditing: vi.fn(),
    onOpenAllFilesInDirectory: vi.fn().mockResolvedValue(undefined),
    clipboardActions: {} as ExplorerMenuContext['clipboardActions'],
    flashFeedback: vi.fn(),
    createEnvTemplateFile: vi.fn().mockResolvedValue(undefined),
    showProperties: vi.fn(),
    ...overrides,
  }
}

const labelsOf = (ctx: ExplorerMenuContext) =>
  buildExplorerMenuItems(ctx)
    .filter((item) => !item.separator)
    .map((item) => item.label)

describe('buildExplorerMenuItems', () => {
  it.each([
    { name: 'a file', isDir: false, present: 'Copy Path', absent: 'New File' },
    { name: 'a directory', isDir: true, present: 'New File', absent: 'Copy Content' },
  ])('offers $present and not $absent for $name', ({ isDir, present, absent }) => {
    const labels = labelsOf(context({ isDir, path: isDir ? 'api' : 'api/main.go' }))

    expect(labels).toContain(present)
    expect(labels).not.toContain(absent)
  })

  it('keeps ids unique so the menu can key its rows', () => {
    const ids = buildExplorerMenuItems(context({ isDir: true, path: 'api' })).map((i) => i.id)

    expect(new Set(ids).size).toBe(ids.length)
  })

  it('offers Properties and routes it to the dialog', () => {
    const ctx = context({})

    buildExplorerMenuItems(ctx)
      .find((item) => item.label === 'Properties')
      ?.onClick()

    expect(ctx.showProperties).toHaveBeenCalledWith('api/main.go')
  })

  it.each([
    { path: '.env', creatable: true, expected: true },
    { path: 'main.go', creatable: true, expected: false },
    { path: '.env', creatable: false, expected: false },
  ])(
    'offers env templates for $path when creatable is $creatable: $expected',
    ({ path, creatable, expected }) => {
      const ctx = context({
        path,
        onCreateNewFileInDirectory: creatable ? vi.fn() : undefined,
      })

      expect(labelsOf(ctx).some((label) => /\.env\./.test(String(label)))).toBe(expected)
    },
  )
})
