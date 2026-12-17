import { describe, expect, it } from 'vitest'
import { editor, MarkerSeverity, Selection } from 'monaco-editor/esm/vs/editor/editor.api.js'
import {
  pathsMatch,
  toEditorPosition,
  toEditorRange,
  toMonacoMarker,
} from '@/features/editor/monaco/editor-conversions'

const RANGE = { start: { line: 1, character: 2 }, end: { line: 3, character: 4 } }

function diagnostic(severity: string) {
  return { severity, message: 'm', source: 's', code: 'c', range: RANGE, filePath: '/a.ts' }
}

describe('toEditorPosition', () => {
  it('converts a one-based monaco position to a zero-based editor position with its offset', () => {
    const model = editor.createModel('ab\ncd')
    expect(toEditorPosition(model, { lineNumber: 2, column: 2 })).toEqual({
      line: 1,
      column: 1,
      offset: 4,
    })
    model.dispose()
  })
})

describe('toEditorRange', () => {
  it('returns undefined for an empty selection', () => {
    const model = editor.createModel('ab')
    expect(toEditorRange(model, new Selection(1, 2, 1, 2))).toBeUndefined()
    model.dispose()
  })

  it('returns the zero-based start and end of a selection', () => {
    const model = editor.createModel('ab\ncd')
    const range = toEditorRange(model, new Selection(1, 1, 2, 2))
    expect(range?.start).toEqual({ line: 0, column: 0, offset: 0 })
    expect(range?.end).toEqual({ line: 1, column: 1, offset: 4 })
    model.dispose()
  })
})

describe('toMonacoMarker', () => {
  it.each([
    ['error', MarkerSeverity.Error],
    ['Warning', MarkerSeverity.Warning],
    ['hint', MarkerSeverity.Hint],
    ['information', MarkerSeverity.Info],
  ])('maps the %s severity', (severity, expected) => {
    expect(toMonacoMarker(diagnostic(severity)).severity).toBe(expected)
  })

  it('converts the zero-based lsp range to one-based marker lines and columns', () => {
    expect(toMonacoMarker(diagnostic('error'))).toMatchObject({
      startLineNumber: 2,
      startColumn: 3,
      endLineNumber: 4,
      endColumn: 5,
    })
  })
})

describe('pathsMatch', () => {
  it.each([
    ['/a/b.ts', '/a/b.ts', true],
    ['/repo/a/b.ts', 'a/b.ts', true],
    ['a/b.ts', '/repo/a/b.ts', true],
    ['/a/b.ts', '/a/c.ts', false],
  ])('%s vs %s: %s', (a, b, expected) => {
    expect(pathsMatch(a, b)).toBe(expected)
  })
})
