import { editor as monacoEditor, Uri } from 'monaco-editor/esm/vs/editor/editor.api.js'
import { afterEach, describe, expect, it, vi } from 'vitest'

const { readDocumentFromDisk } = vi.hoisted(() => ({ readDocumentFromDisk: vi.fn() }))
vi.mock('@/lib/api/document/documents', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/api/document/documents')>()),
  readDocumentFromDisk,
}))

import { documentUri } from '@/features/editor/documents/registry/document-ref'
import {
  ensurePreviewModels,
  isOutsideWorkspace,
  modelFor,
  toMonacoLocations,
} from '@/features/editor/lsp/edit/peek-models'
import { workspaceRef } from '@/lib/api/document/documents'

const range = { start: { line: 1, character: 2 }, end: { line: 3, character: 4 } }
const uriOf = (path: string) => documentUri(workspaceRef('ws-1', path))

afterEach(async () => {
  await ensurePreviewModels([])
  monacoEditor.getModels().forEach((model) => model.dispose())
  vi.clearAllMocks()
})

describe('isOutsideWorkspace', () => {
  it.each([
    ['/etc/hosts', true],
    ['C:\\x\\y.ts', true],
    ['\\\\share\\y.ts', true],
    ['src/a.ts', false],
    ['./a.ts', false],
  ])('%s gives %s', (path, expected) => {
    expect(isOutsideWorkspace(path)).toBe(expected)
  })
})

describe('toMonacoLocations', () => {
  it('keeps workspace files with one-based ranges and drops outside ones', () => {
    const locations = toMonacoLocations('ws-1', [
      { filePath: 'src/a.ts', range },
      { filePath: '/usr/lib/b.ts', range },
    ])
    expect(locations).toHaveLength(1)
    expect(locations[0]?.uri.toString()).toBe(Uri.parse(uriOf('src/a.ts')).toString())
    expect(locations[0]?.range).toEqual({
      startLineNumber: 2,
      startColumn: 3,
      endLineNumber: 4,
      endColumn: 5,
    })
  })
})

describe('modelFor', () => {
  it('finds an existing model of the workspace file and nothing otherwise', () => {
    expect(modelFor('ws-1', 'src/a.ts')).toBeNull()
    const created = monacoEditor.createModel('x', 'typescript', Uri.parse(uriOf('src/a.ts')))
    expect(modelFor('ws-1', 'src/a.ts')).toBe(created)
  })
})

describe('ensurePreviewModels', () => {
  const locationOf = (path: string) => ({
    uri: Uri.parse(uriOf(path)),
    range: { startLineNumber: 1, startColumn: 1, endLineNumber: 1, endColumn: 1 },
  })

  it('creates a model with the file text and language for a file that is not open', async () => {
    readDocumentFromDisk.mockResolvedValue('const a = 1')
    await ensurePreviewModels([locationOf('src/a.ts')])
    const model = modelFor('ws-1', 'src/a.ts')
    expect(model?.getValue()).toBe('const a = 1')
    expect(model?.getLanguageId()).toBe('typescript')
  })

  it('does not read a file that already has a model', async () => {
    monacoEditor.createModel('open', 'typescript', Uri.parse(uriOf('src/a.ts')))
    await ensurePreviewModels([locationOf('src/a.ts')])
    expect(readDocumentFromDisk).not.toHaveBeenCalled()
    expect(modelFor('ws-1', 'src/a.ts')?.getValue()).toBe('open')
  })

  it('skips a file that is missing on disk', async () => {
    readDocumentFromDisk.mockResolvedValue(null)
    await ensurePreviewModels([locationOf('src/gone.ts')])
    expect(modelFor('ws-1', 'src/gone.ts')).toBeNull()
  })

  it('reads each file once however many locations point into it', async () => {
    readDocumentFromDisk.mockResolvedValue('x')
    await ensurePreviewModels([locationOf('src/a.ts'), locationOf('src/a.ts')])
    expect(readDocumentFromDisk).toHaveBeenCalledOnce()
  })

  it('disposes the models of an earlier peek that nothing holds', async () => {
    readDocumentFromDisk.mockResolvedValue('x')
    await ensurePreviewModels([locationOf('src/a.ts')])
    const first = modelFor('ws-1', 'src/a.ts')
    await ensurePreviewModels([])
    expect(first?.isDisposed()).toBe(true)
  })
})
