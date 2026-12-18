import type * as Monaco from 'monaco-editor'
import type {
  CodeAction,
  Command,
  CompletionItem,
  CompletionList,
  Diagnostic,
  DocumentSymbol,
  Hover,
  MarkedString,
  MarkupContent,
  ParameterInformation,
  SignatureHelp,
  SignatureInformation,
  SymbolInformation,
  TextEdit,
} from 'vscode-languageserver-types'
import type { DaemonWorkspaceEdit } from '../edit/daemon-workspace-edit'
import type { LspRange } from './lsp-range'

export function toMonacoRange(range: LspRange): Monaco.IRange {
  return {
    startLineNumber: range.start.line + 1,
    startColumn: range.start.character + 1,
    endLineNumber: range.end.line + 1,
    endColumn: range.end.character + 1,
  }
}

export function toLspPosition(position: Monaco.IPosition): { line: number; character: number } {
  return { line: position.lineNumber - 1, character: position.column - 1 }
}

export function toLspRange(range: Monaco.IRange): LspRange {
  return {
    start: { line: range.startLineNumber - 1, character: range.startColumn - 1 },
    end: { line: range.endLineNumber - 1, character: range.endColumn - 1 },
  }
}

const COMPLETION_KIND: Record<number, number> = {
  1: 18,
  2: 0,
  3: 1,
  4: 2,
  5: 3,
  6: 4,
  7: 5,
  8: 7,
  9: 8,
  10: 9,
  11: 12,
  12: 13,
  13: 15,
  14: 17,
  15: 28,
  16: 19,
  17: 20,
  18: 21,
  19: 23,
  20: 16,
  21: 14,
  22: 6,
  23: 10,
  24: 11,
  25: 24,
}
const MONACO_COMPLETION_TEXT = 18
const INSERT_AS_SNIPPET = 4
const LSP_INSERT_TEXT_FORMAT_SNIPPET = 2
const LSP_DEPRECATED_TAG = 1
const MONACO_DEPRECATED_TAGS = [1]
const MONACO_SYMBOL_KIND_OFFSET = 1
const LSP_SEVERITY_BY_MARKER_SEVERITY: Record<number, Diagnostic['severity']> = { 8: 1, 4: 2, 2: 3 }
const LSP_SEVERITY_HINT = 4

const isString = (value: unknown): value is string => typeof value === 'string'

function toMarkdown(
  content: MarkupContent | MarkedString | MarkedString[] | string | undefined | null,
): Monaco.IMarkdownString[] {
  if (content === undefined || content === null) return []
  if (Array.isArray(content)) return content.flatMap((part) => toMarkdown(part))
  if (isString(content)) return content ? [{ value: content }] : []
  if ('kind' in content) {
    if (!content.value) return []
    return content.kind === 'markdown'
      ? [{ value: content.value }]
      : [{ value: escapeMarkdown(content.value) }]
  }
  return content.value ? [{ value: '```' + content.language + '\n' + content.value + '\n```' }] : []
}

function escapeMarkdown(text: string): string {
  return text.replace(/[\\`*_{}[\]()#+\-.!|<>]/g, '\\$&')
}

function documentation(
  doc: string | MarkupContent | undefined,
): string | Monaco.IMarkdownString | undefined {
  if (doc === undefined) return undefined
  if (isString(doc)) return doc
  return doc.kind === 'markdown' ? { value: doc.value } : doc.value
}

function isInsertReplaceEdit(
  edit: CompletionItem['textEdit'],
): edit is { newText: string; insert: LspRange; replace: LspRange } {
  return !!edit && 'insert' in edit
}

function completionLabel(item: CompletionItem): Monaco.languages.CompletionItemLabel | string {
  if (!item.labelDetails) return item.label
  return {
    label: item.label,
    detail: item.labelDetails.detail,
    description: item.labelDetails.description,
  }
}

function completionEdit(
  item: CompletionItem,
  defaultRange: Monaco.IRange,
): { insertText: string; range: Monaco.IRange | Monaco.languages.CompletionItemRanges } {
  const edit = item.textEdit
  if (!edit) return { insertText: item.insertText ?? item.label, range: defaultRange }
  if (!isInsertReplaceEdit(edit))
    return { insertText: edit.newText, range: toMonacoRange(edit.range) }
  return {
    insertText: edit.newText,
    range: { insert: toMonacoRange(edit.insert), replace: toMonacoRange(edit.replace) },
  }
}

export function toMonacoTextEdit(edit: TextEdit): Monaco.languages.TextEdit {
  return { range: toMonacoRange(edit.range), text: edit.newText }
}

function isDeprecated(item: CompletionItem): boolean {
  return Boolean(item.deprecated) || Boolean(item.tags?.includes(LSP_DEPRECATED_TAG))
}

function completionItemToMonaco(
  item: CompletionItem,
  defaultRange: Monaco.IRange,
): Monaco.languages.CompletionItem {
  const { insertText, range } = completionEdit(item, defaultRange)
  const isSnippet = item.insertTextFormat === LSP_INSERT_TEXT_FORMAT_SNIPPET
  return {
    label: completionLabel(item),
    kind: COMPLETION_KIND[item.kind ?? 1] ?? MONACO_COMPLETION_TEXT,
    detail: item.detail,
    documentation: documentation(item.documentation),
    sortText: item.sortText,
    filterText: item.filterText,
    preselect: item.preselect,
    insertText,
    insertTextRules: isSnippet ? INSERT_AS_SNIPPET : undefined,
    range,
    additionalTextEdits: item.additionalTextEdits?.map(toMonacoTextEdit),
    tags: isDeprecated(item) ? MONACO_DEPRECATED_TAGS : undefined,
  }
}

export function completionToMonaco(
  result: CompletionList | CompletionItem[] | null,
  defaultRange: Monaco.IRange,
): Monaco.languages.CompletionList {
  if (!result) return { suggestions: [] }
  const items = Array.isArray(result) ? result : result.items
  const incomplete = Array.isArray(result) ? false : result.isIncomplete
  const suggestions = items.map((item) => completionItemToMonaco(item, defaultRange))
  return { suggestions, incomplete }
}

export function hoverToMonaco(hover: Hover | null): Monaco.languages.Hover | null {
  if (!hover) return null
  const contents = toMarkdown(hover.contents)
  if (contents.length === 0) return null
  return { contents, range: hover.range ? toMonacoRange(hover.range) : undefined }
}

function parameterToMonaco(param: ParameterInformation): Monaco.languages.ParameterInformation {
  return { label: param.label, documentation: documentation(param.documentation) }
}

function signatureToMonaco(sig: SignatureInformation): Monaco.languages.SignatureInformation {
  return {
    label: sig.label,
    documentation: documentation(sig.documentation),
    activeParameter: sig.activeParameter ?? undefined,
    parameters: (sig.parameters ?? []).map(parameterToMonaco),
  }
}

export function signatureHelpToMonaco(
  help: SignatureHelp | null,
): Monaco.languages.SignatureHelpResult | null {
  if (!help || help.signatures.length === 0) return null
  const value = {
    activeSignature: help.activeSignature ?? 0,
    activeParameter: help.activeParameter ?? 0,
    signatures: help.signatures.map(signatureToMonaco),
  }
  return { value, dispose() {} }
}

function isDocumentSymbol(symbol: DocumentSymbol | SymbolInformation): symbol is DocumentSymbol {
  return 'selectionRange' in symbol
}

function documentSymbolToMonaco(symbol: DocumentSymbol): Monaco.languages.DocumentSymbol {
  return {
    name: symbol.name,
    detail: symbol.detail ?? '',
    kind: symbol.kind - MONACO_SYMBOL_KIND_OFFSET,
    tags: symbol.deprecated ? MONACO_DEPRECATED_TAGS : [],
    range: toMonacoRange(symbol.range),
    selectionRange: toMonacoRange(symbol.selectionRange),
    children: symbol.children?.map(documentSymbolToMonaco),
  }
}

function symbolInformationToMonaco(symbol: SymbolInformation): Monaco.languages.DocumentSymbol {
  const range = toMonacoRange(symbol.location.range)
  return {
    name: symbol.name,
    detail: symbol.containerName ?? '',
    kind: symbol.kind - MONACO_SYMBOL_KIND_OFFSET,
    tags: symbol.deprecated ? MONACO_DEPRECATED_TAGS : [],
    range,
    selectionRange: range,
    containerName: symbol.containerName,
  }
}

function symbolToMonaco(
  symbol: DocumentSymbol | SymbolInformation,
): Monaco.languages.DocumentSymbol {
  return isDocumentSymbol(symbol)
    ? documentSymbolToMonaco(symbol)
    : symbolInformationToMonaco(symbol)
}

export function documentSymbolsToMonaco(
  symbols: Array<DocumentSymbol | SymbolInformation> | null,
): Monaco.languages.DocumentSymbol[] {
  return (symbols ?? []).map(symbolToMonaco)
}

export function markerToLspDiagnostic(marker: Monaco.editor.IMarkerData): Diagnostic {
  const severity = LSP_SEVERITY_BY_MARKER_SEVERITY[marker.severity] ?? LSP_SEVERITY_HINT
  const code = isString(marker.code) ? marker.code : (marker.code?.value ?? undefined)
  return {
    range: toLspRange(marker),
    severity,
    message: marker.message,
    source: marker.source,
    code,
  }
}

function isDocumentEdit(
  change: unknown,
): change is { textDocument: { uri: string }; edits: TextEdit[] } {
  return typeof change === 'object' && change !== null && 'textDocument' in change
}

export function workspaceEditByPath(edit: DaemonWorkspaceEdit | null): Map<string, TextEdit[]> {
  const byPath = new Map<string, TextEdit[]>()
  if (!edit) return byPath
  for (const [path, edits] of Object.entries(edit.changes ?? {})) {
    byPath.set(path, [...(byPath.get(path) ?? []), ...edits])
  }
  for (const change of (edit.documentChanges ?? []).filter(isDocumentEdit)) {
    const path = change.textDocument.uri
    byPath.set(path, [...(byPath.get(path) ?? []), ...change.edits])
  }
  return byPath
}

export function isCommand(action: Command | CodeAction): action is Command {
  return isString((action as Command).command)
}
