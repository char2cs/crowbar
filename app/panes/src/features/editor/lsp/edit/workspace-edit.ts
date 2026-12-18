interface LspPosition {
  line: number
  character: number
}

interface LspTextEdit {
  range: {
    start: LspPosition
    end: LspPosition
  }
  newText: string
}

interface TextDocumentEdit {
  textDocument: {
    uri: string
  }
  edits: LspTextEdit[]
}

export interface WorkspaceEdit {
  changes?: Record<string, LspTextEdit[]>
  documentChanges?: Array<TextDocumentEdit | unknown>
}

interface WorkspaceEditApplyResult {
  editedFiles: number
}

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}

const isNumber = (value: unknown): value is number => typeof value === 'number'

function isPosition(value: unknown): value is LspPosition {
  return isObject(value) && isNumber(value.line) && isNumber(value.character)
}

function isTextEdit(value: unknown): value is LspTextEdit {
  return (
    isObject(value) &&
    isObject(value.range) &&
    isPosition(value.range.start) &&
    isPosition(value.range.end) &&
    typeof value.newText === 'string'
  )
}

function isTextDocumentEdit(value: unknown): value is TextDocumentEdit {
  return (
    isObject(value) &&
    isObject(value.textDocument) &&
    typeof value.textDocument.uri === 'string' &&
    Array.isArray(value.edits) &&
    value.edits.every(isTextEdit)
  )
}

function filePathFromUri(uri: string): string {
  if (!uri.startsWith('file://')) return uri

  try {
    const url = new URL(uri)
    return decodeURIComponent(url.pathname)
  } catch {
    return decodeURIComponent(uri.replace(/^file:\/\//, ''))
  }
}

function buildLineStartOffsets(content: string): number[] {
  const afterNewlines = [...content.matchAll(/\n/g)].map((match) => match.index + 1)
  return [0, ...afterNewlines]
}

function offsetFromPositionWithLineStarts(
  content: string,
  position: LspPosition,
  lineStarts: number[],
): number {
  const targetLine = Math.max(0, Math.trunc(position.line))
  if (targetLine >= lineStarts.length) {
    return content.length
  }

  const lineStart = lineStarts[targetLine] ?? 0
  const nextLineStart = lineStarts[targetLine + 1]
  const lineEnd =
    nextLineStart === undefined ? content.length : Math.max(lineStart, nextLineStart - 1)
  const character = Math.max(0, Math.trunc(position.character))

  return Math.max(0, Math.min(content.length, lineStart + Math.min(character, lineEnd - lineStart)))
}

export function applyTextEditsToContent(content: string, edits: LspTextEdit[]): string {
  const lineStarts = buildLineStartOffsets(content)
  const sortedEdits = edits
    .map((edit) => ({
      edit,
      startOffset: offsetFromPositionWithLineStarts(content, edit.range.start, lineStarts),
      endOffset: offsetFromPositionWithLineStarts(content, edit.range.end, lineStarts),
    }))
    .sort((a, b) => b.startOffset - a.startOffset || b.endOffset - a.endOffset)

  return sortedEdits.reduce((nextContent, { edit, startOffset, endOffset }) => {
    return nextContent.slice(0, startOffset) + edit.newText + nextContent.slice(endOffset)
  }, content)
}

function collectWorkspaceTextEdits(edit: WorkspaceEdit): Map<string, LspTextEdit[]> {
  const editsByFile = new Map<string, LspTextEdit[]>()

  for (const [uri, edits] of Object.entries(edit.changes ?? {})) {
    editsByFile.set(filePathFromUri(uri), [...edits])
  }

  for (const documentChange of edit.documentChanges ?? []) {
    if (!isTextDocumentEdit(documentChange)) continue

    const filePath = filePathFromUri(documentChange.textDocument.uri)
    const existing = editsByFile.get(filePath) ?? []
    editsByFile.set(filePath, [...existing, ...documentChange.edits])
  }

  return editsByFile
}

async function editFile(workspaceId: string, filePath: string, edits: LspTextEdit[]) {
  const [{ readDocument, workspaceRef, writeDocument }, { documentText, replaceDocumentText }] =
    await Promise.all([
      import('@/lib/api/document/documents'),
      import('@/features/editor/documents/model/document-text'),
    ])
  const ref = workspaceRef(workspaceId, filePath)
  const open = documentText(ref)
  if (open !== null) {
    replaceDocumentText(ref, applyTextEditsToContent(open, edits))
    return
  }
  const { text } = await readDocument(ref)
  await writeDocument(ref, applyTextEditsToContent(text, edits))
}

export async function applyWorkspaceEdit(
  edit: WorkspaceEdit,
  workspaceId: string,
): Promise<WorkspaceEditApplyResult> {
  const editsByFile = collectWorkspaceTextEdits(edit)

  await Promise.all(
    Array.from(editsByFile, ([filePath, edits]) => editFile(workspaceId, filePath, edits)),
  )

  return { editedFiles: editsByFile.size }
}
