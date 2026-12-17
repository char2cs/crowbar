import { afterEach, describe, expect, it } from 'vitest'
import { editor, Uri } from 'monaco-editor/esm/vs/editor/editor.api.js'
import { isOutsideWorkspace, modelFor, toMonacoLocations } from '@/features/editor/lsp/peek-models'
import { documentUri } from '@/features/editor/documents/document-ref'
import { workspaceRef } from '@/lib/api/documents'

const RANGE = { start: { line: 0, character: 1 }, end: { line: 2, character: 3 } }

describe('isOutsideWorkspace', () => {
  it.each([
    ['/usr/lib/x.go', true],
    ['C:\\proj\\x.go', true],
    ['src/x.go', false],
    ['x.go', false],
  ])('%s is outside the workspace: %s', (path, expected) => {
    expect(isOutsideWorkspace(path)).toBe(expected)
  })
})

describe('toMonacoLocations', () => {
  it('maps in-workspace locations to document uris and drops the ones outside it', () => {
    const locations = toMonacoLocations('ws-1', [
      { filePath: 'src/a.go', range: RANGE },
      { filePath: '/usr/lib/b.go', range: RANGE },
    ])

    expect(locations).toHaveLength(1)
    expect(locations[0].uri.toString()).toBe(
      Uri.parse(documentUri(workspaceRef('ws-1', 'src/a.go'))).toString(),
    )
    expect(locations[0].range).toEqual({
      startLineNumber: 1,
      startColumn: 2,
      endLineNumber: 3,
      endColumn: 4,
    })
  })
})

describe('modelFor', () => {
  const created: ReturnType<typeof editor.createModel>[] = []

  afterEach(() => {
    for (const model of created.splice(0)) model.dispose()
  })

  it('finds the model open for a workspace file and nothing for any other', () => {
    const uri = Uri.parse(documentUri(workspaceRef('ws-1', 'src/a.go')))
    created.push(editor.createModel('package a', 'go', uri))

    expect(modelFor('ws-1', 'src/a.go')?.uri.toString()).toBe(uri.toString())
    expect(modelFor('ws-2', 'src/a.go')).toBeNull()
  })
})
