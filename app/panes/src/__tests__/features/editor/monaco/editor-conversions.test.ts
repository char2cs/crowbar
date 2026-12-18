import { MarkerSeverity, Selection } from 'monaco-editor/esm/vs/editor/editor.api.js'
import type * as Monaco from 'monaco-editor'
import { describe, expect, it } from 'vitest'
import {
  pathsMatch,
  toEditorPosition,
  toEditorRange,
  toMonacoMarker,
} from '@/features/editor/monaco/editor-conversions'

const model = {
  getOffsetAt: (p: Monaco.IPosition) => p.lineNumber * 1000 + p.column,
} as Monaco.editor.ITextModel

describe('toEditorPosition', () => {
  it('turns one-based monaco positions into zero-based ones with the model offset', () => {
    expect(toEditorPosition(model, { lineNumber: 3, column: 5 })).toEqual({
      line: 2,
      column: 4,
      offset: 3005,
    })
  })
})

describe('toEditorRange', () => {
  it('is undefined for an empty selection', () => {
    expect(toEditorRange(model, new Selection(2, 2, 2, 2))).toBeUndefined()
  })

  it('converts both ends of a selection', () => {
    expect(toEditorRange(model, new Selection(1, 1, 2, 3))).toEqual({
      start: { line: 0, column: 0, offset: 1001 },
      end: { line: 1, column: 2, offset: 2003 },
    })
  })
})

describe('toMonacoMarker', () => {
  const diagnostic = (severity: string) => ({
    severity,
    message: 'boom',
    source: 'tsc',
    code: 'E1',
    range: { start: { line: 0, character: 1 }, end: { line: 2, character: 3 } },
  })

  it.each([
    ['error', MarkerSeverity.Error],
    ['Warning', MarkerSeverity.Warning],
    ['hint', MarkerSeverity.Hint],
    ['information', MarkerSeverity.Info],
    ['other', MarkerSeverity.Info],
  ])('maps severity %s', (severity, expected) => {
    expect(toMonacoMarker(diagnostic(severity) as never).severity).toBe(expected)
  })

  it('converts the range to one-based lines and columns', () => {
    expect(toMonacoMarker(diagnostic('error') as never)).toMatchObject({
      message: 'boom',
      source: 'tsc',
      code: 'E1',
      startLineNumber: 1,
      startColumn: 2,
      endLineNumber: 3,
      endColumn: 4,
    })
  })
})

describe('pathsMatch', () => {
  it.each([
    ['a/b.ts', 'a/b.ts', true],
    ['/ws/a/b.ts', 'a/b.ts', true],
    ['a/b.ts', '/ws/a/b.ts', true],
    ['a/b.ts', 'a/c.ts', false],
  ])('%s vs %s gives %s', (a, b, expected) => {
    expect(pathsMatch(a, b)).toBe(expected)
  })
})
