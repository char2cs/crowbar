import { MarkerSeverity } from 'monaco-editor/esm/vs/editor/editor.api.js'
import type * as Monaco from 'monaco-editor'
import type { Position } from '../types/position'
import type { Range } from '../types/range'
import type { LspDiagnostic } from '../lsp/conversion/lsp-diagnostic'

export function toEditorPosition(
  model: Monaco.editor.ITextModel,
  position: Monaco.IPosition,
): Position {
  return {
    line: position.lineNumber - 1,
    column: position.column - 1,
    offset: model.getOffsetAt(position),
  }
}

export function toEditorRange(
  model: Monaco.editor.ITextModel,
  selection: Monaco.Selection,
): Range | undefined {
  if (selection.isEmpty()) return undefined
  const start = selection.getStartPosition()
  const end = selection.getEndPosition()
  return {
    start: toEditorPosition(model, start),
    end: toEditorPosition(model, end),
  }
}

function severityToMonaco(severity: string): Monaco.MarkerSeverity {
  switch (severity.toLowerCase()) {
    case 'error':
      return MarkerSeverity.Error
    case 'warning':
      return MarkerSeverity.Warning
    case 'hint':
      return MarkerSeverity.Hint
    default:
      return MarkerSeverity.Info
  }
}

export function toMonacoMarker(diagnostic: LspDiagnostic): Monaco.editor.IMarkerData {
  return {
    severity: severityToMonaco(diagnostic.severity),
    message: diagnostic.message,
    source: diagnostic.source,
    code: diagnostic.code,
    startLineNumber: diagnostic.range.start.line + 1,
    startColumn: diagnostic.range.start.character + 1,
    endLineNumber: diagnostic.range.end.line + 1,
    endColumn: diagnostic.range.end.character + 1,
  }
}

export function pathsMatch(a: string, b: string): boolean {
  if (a === b) return true
  return a.endsWith(b) || b.endsWith(a)
}
