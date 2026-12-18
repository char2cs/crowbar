import { editor as monacoEditor, languages } from 'monaco-editor/esm/vs/editor/editor.api.js'
import type * as Monaco from 'monaco-editor'
import type {
  CodeAction,
  CodeLens,
  Command,
  CompletionItem,
  CompletionList,
  DocumentSymbol,
  Hover,
  SignatureHelp,
  SymbolInformation,
  TextEdit,
} from 'vscode-languageserver-types'
import { useJumpListStore } from '@/features/editor/stores/jump-list-store'
import { toast } from '@/features/window/stores/notice/toast-store'
import { refFromUri } from '@/features/editor/documents/registry/document-ref'
import { findDocumentBuffer } from '@/features/editor/documents/open/open-document'
import { revealInEditor } from '@/features/editor/lib/buffer/reveal'
import type { DaemonLocation } from '../client/daemon-location'
import type { DaemonWorkspaceEdit } from '../edit/daemon-workspace-edit'
import { LspClient } from '../client/lsp-client'
import { query } from '../client/lsp-query'
import type { ModelTarget } from '../convert/model-target'
import {
  ensurePreviewModels,
  isOutsideWorkspace,
  modelFor,
  toMonacoLocations,
} from '../edit/peek-models'
import { lspDocumentSemanticTokensProvider } from './semantic-tokens'
import {
  completionToMonaco,
  documentSymbolsToMonaco,
  hoverToMonaco,
  isCommand,
  markerToLspDiagnostic,
  signatureHelpToMonaco,
  toLspPosition,
  toLspRange,
  toMonacoRange,
  toMonacoTextEdit,
  workspaceEditByPath,
} from '../convert/lsp-to-monaco'
import { applyWorkspaceEdit } from '../edit/workspace-edit'
import { report } from '@/lib/errors/report'

const LSP_LANGUAGES = ['go', 'typescript', 'javascript', 'python', 'java', 'c', 'cpp']

const RUN_COMMAND = 'crowbar.lsp.runCommand'
const COMPLETION_TRIGGERS = ['.', ':', '<', '"', "'", '/', '@', '>', '#']
const SIGNATURE_TRIGGERS = ['(', ',']
const SIGNATURE_RETRIGGERS = [')']

interface EditEntry {
  path: string
  edits: TextEdit[]
  model: Monaco.editor.ITextModel | null
}

function editEntries(wsId: string, edit: DaemonWorkspaceEdit | null): EditEntry[] {
  return [...workspaceEditByPath(edit)].map(([path, edits]) => ({
    path,
    edits,
    model: modelFor(wsId, path),
  }))
}

function unresolvedEdit(entries: EditEntry[]): DaemonWorkspaceEdit | null {
  const unresolved = entries.filter((entry) => !entry.model)
  if (unresolved.length === 0) return null
  return { changes: Object.fromEntries(unresolved.map(({ path, edits }) => [path, edits])) }
}

function splitWorkspaceEdit(
  wsId: string,
  edit: DaemonWorkspaceEdit | null,
): { monacoEdits: Monaco.languages.IWorkspaceTextEdit[]; rest: DaemonWorkspaceEdit | null } {
  const entries = editEntries(wsId, edit)
  const monacoEdits = entries.flatMap(({ model, edits }) =>
    model
      ? edits.map((e) => ({
          resource: model.uri,
          versionId: undefined,
          textEdit: toMonacoTextEdit(e),
        }))
      : [],
  )
  return { monacoEdits, rest: unresolvedEdit(entries) }
}

function applyModelEdits(model: Monaco.editor.ITextModel, edits: TextEdit[]): void {
  model.pushStackElement()
  model.pushEditOperations([], edits.map(toMonacoTextEdit), () => null)
  model.pushStackElement()
}

async function applyEdit(wsId: string, edit: DaemonWorkspaceEdit): Promise<void> {
  const entries = editEntries(wsId, edit)
  entries.forEach(({ model, edits }) => {
    if (model) applyModelEdits(model, edits)
  })
  const rest = unresolvedEdit(entries)
  if (rest) await applyWorkspaceEdit(rest, wsId)
}

async function runCommand(
  wsId: string,
  path: string,
  edit: DaemonWorkspaceEdit | null,
  command: Command | null,
): Promise<void> {
  if (edit) await applyEdit(wsId, edit)
  if (!command) return
  const outcome = await LspClient.getInstance().request<{ edits: DaemonWorkspaceEdit[] }>(
    wsId,
    'executeCommand',
    { path, command: command.command, arguments: command.arguments },
  )
  await (outcome?.edits ?? []).reduce(
    (applied, commandEdit) => applied.then(() => applyEdit(wsId, commandEdit)),
    Promise.resolve(),
  )
}

function runCommandFor(
  target: ModelTarget,
  title: string,
  command: Command | null,
  edit: DaemonWorkspaceEdit | null = null,
): Monaco.languages.Command {
  return { id: RUN_COMMAND, title, arguments: [target.wsId, target.path, edit, command] }
}

function lensCommand(
  target: ModelTarget,
  command: Command | undefined,
): Monaco.languages.Command | undefined {
  if (!command) return undefined
  return command.command
    ? runCommandFor(target, command.title, command)
    : { id: '', title: command.title }
}

function toCodeAction(
  target: ModelTarget,
  action: Command | CodeAction,
): Monaco.languages.CodeAction {
  if (isCommand(action)) {
    return { title: action.title, command: runCommandFor(target, action.title, action) }
  }
  const { monacoEdits, rest } = splitWorkspaceEdit(target.wsId, action.edit ?? null)
  const command = action.command ?? null
  return {
    title: action.title,
    kind: action.kind,
    isPreferred: action.isPreferred,
    edit: monacoEdits.length > 0 ? { edits: monacoEdits } : undefined,
    command: rest || command ? runCommandFor(target, action.title, command, rest) : undefined,
  }
}

function recordJumpFrom(source: Monaco.editor.ICodeEditor): void {
  const model = source.getModel()
  const doc = model ? refFromUri(model.uri.toString()) : null
  const position = source.getPosition()
  const buffer = doc ? findDocumentBuffer(doc) : null
  const incomplete = !model || !doc || !position || !buffer
  if (incomplete) return
  useJumpListStore.getState().actions.pushEntry({
    bufferId: buffer.id,
    doc,
    line: position.lineNumber - 1,
    column: position.column - 1,
    offset: model.getOffsetAt(position),
    scrollTop: source.getScrollTop(),
    scrollLeft: source.getScrollLeft(),
  })
}

function positionOf(selectionOrPosition?: Monaco.IRange | Monaco.IPosition) {
  if (!selectionOrPosition) return undefined
  if ('lineNumber' in selectionOrPosition) return toLspPosition(selectionOrPosition)
  return {
    line: selectionOrPosition.startLineNumber - 1,
    character: selectionOrPosition.startColumn - 1,
  }
}

function codeActionList(actions: Monaco.languages.CodeAction[]): Monaco.languages.CodeActionList {
  return { actions, dispose() {} }
}

type CompletionProvider = Monaco.languages.CompletionItemProvider
type CodeActionProvider = Monaco.languages.CodeActionProvider
type CodeLensProvider = Monaco.languages.CodeLensProvider

type RunCommandArgs = [
  wsId: string,
  path: string,
  edit: DaemonWorkspaceEdit | null,
  command: Command | null,
]

const handleRunCommand = (
  _accessor: unknown,
  ...[wsId, path, edit, command]: RunCommandArgs
): void => {
  void runCommand(wsId, path, edit, command).catch((error: unknown) =>
    report(error, { action: 'Command failed' }),
  )
}

const openCodeEditor: Monaco.editor.ICodeEditorOpener['openCodeEditor'] = (
  source,
  resource,
  selectionOrPosition,
) => {
  const doc = refFromUri(resource.toString())
  if (!doc) return false
  recordJumpFrom(source)
  void revealInEditor({ doc, position: positionOf(selectionOrPosition) }).catch((error: unknown) =>
    report(error, { action: 'Could not open file' }),
  )
  return true
}

const provideCompletionItems: CompletionProvider['provideCompletionItems'] = async (
  model,
  position,
  _context,
  token,
) => {
  const response = await query<CompletionList | CompletionItem[]>(
    model,
    { route: 'completion', body: { position: toLspPosition(position) } },
    token,
  )
  const word = model.getWordUntilPosition(position)
  const defaultRange = {
    startLineNumber: position.lineNumber,
    startColumn: word.startColumn,
    endLineNumber: position.lineNumber,
    endColumn: word.endColumn,
  }
  return completionToMonaco(response?.result ?? null, defaultRange)
}

const provideHover: Monaco.languages.HoverProvider['provideHover'] = async (
  model,
  position,
  token,
) => {
  const response = await query<Hover>(
    model,
    { route: 'hover', body: { position: toLspPosition(position) } },
    token,
  )
  return hoverToMonaco(response?.result ?? null)
}

const provideSignatureHelp: Monaco.languages.SignatureHelpProvider['provideSignatureHelp'] = async (
  model,
  position,
  token,
) => {
  const response = await query<SignatureHelp>(
    model,
    { route: 'signatureHelp', body: { position: toLspPosition(position) } },
    token,
  )
  return signatureHelpToMonaco(response?.result ?? null)
}

const provideDefinition: Monaco.languages.DefinitionProvider['provideDefinition'] = async (
  model,
  position,
  token,
) => {
  const response = await query<DaemonLocation[]>(
    model,
    {
      route: 'definition',
      body: { position: toLspPosition(position) },
      surface: 'Could not go to definition',
    },
    token,
  )
  if (!response) return null
  const locations = response.result ?? []
  const allOutside = locations.length > 0 && locations.every((l) => isOutsideWorkspace(l.filePath))
  if (!allOutside) return toMonacoLocations(response.target.wsId, locations)
  toast.error('Definition is outside this workspace', locations[0]?.filePath)
  return null
}

const provideReferences: Monaco.languages.ReferenceProvider['provideReferences'] = async (
  model,
  position,
  _context,
  token,
) => {
  const response = await query<DaemonLocation[]>(
    model,
    {
      route: 'references',
      body: { position: toLspPosition(position) },
      surface: 'Could not find references',
    },
    token,
  )
  if (!response?.result) return null
  const locations = toMonacoLocations(response.target.wsId, response.result)
  await ensurePreviewModels(locations)
  return locations
}

const provideRenameEdits: Monaco.languages.RenameProvider['provideRenameEdits'] = async (
  model,
  position,
  newName,
  token,
) => {
  const response = await query<DaemonWorkspaceEdit>(
    model,
    {
      route: 'rename',
      body: { position: toLspPosition(position), newName },
      surface: 'Rename failed',
    },
    token,
  )
  if (!response?.result) return { edits: [] }
  const { monacoEdits, rest } = splitWorkspaceEdit(response.target.wsId, response.result)
  if (rest) await applyWorkspaceEdit(rest, response.target.wsId)
  return { edits: monacoEdits }
}

const provideCodeActions: CodeActionProvider['provideCodeActions'] = async (
  model,
  range,
  context,
  token,
) => {
  const markers = context.markers
  const invoked = context.trigger === languages.CodeActionTriggerType.Invoke
  if (!invoked && markers.length === 0) return codeActionList([])
  const response = await query<Array<Command | CodeAction>>(
    model,
    {
      route: 'codeAction',
      body: { range: toLspRange(range), diagnostics: markers.map(markerToLspDiagnostic) },
    },
    token,
  )
  if (!response) return codeActionList([])
  return codeActionList((response.result ?? []).map((a) => toCodeAction(response.target, a)))
}

const provideDocumentSymbols: Monaco.languages.DocumentSymbolProvider['provideDocumentSymbols'] =
  async (model, token) => {
    const response = await query<Array<DocumentSymbol | SymbolInformation>>(
      model,
      { route: 'documentSymbol', body: {} },
      token,
    )
    return documentSymbolsToMonaco(response?.result ?? null)
  }

function toCodeLens(target: ModelTarget, lens: CodeLens) {
  return { range: toMonacoRange(lens.range), command: lensCommand(target, lens.command), raw: lens }
}

const provideCodeLenses: CodeLensProvider['provideCodeLenses'] = async (model, token) => {
  const response = await query<CodeLens[]>(model, { route: 'codeLens', body: {} }, token)
  const target = response?.target
  const lenses = target ? (response.result ?? []).map((lens) => toCodeLens(target, lens)) : []
  return { lenses, dispose() {} }
}

const resolveCodeLens: NonNullable<CodeLensProvider['resolveCodeLens']> = async (
  model,
  lens,
  token,
) => {
  const raw = (lens as Monaco.languages.CodeLens & { raw?: CodeLens }).raw
  if (lens.command || !raw) return lens
  const response = await query<CodeLens>(
    model,
    { route: 'codeLensResolve', body: { lens: raw } },
    token,
  )
  const command = response ? lensCommand(response.target, response.result?.command) : undefined
  return command ? { ...lens, command } : lens
}

const provideDocumentFormattingEdits: Monaco.languages.DocumentFormattingEditProvider['provideDocumentFormattingEdits'] =
  async (model, options, token) => {
    const response = await query<TextEdit[]>(
      model,
      {
        route: 'formatting',
        body: { options: { tabSize: options.tabSize, insertSpaces: options.insertSpaces } },
        surface: 'Formatting failed',
      },
      token,
    )
    return (response?.result ?? []).map(toMonacoTextEdit)
  }

function registerEditorHooks(): void {
  monacoEditor.registerCommand(RUN_COMMAND, handleRunCommand)
  monacoEditor.registerEditorOpener({ openCodeEditor })
}

function registerNavigationProviders(): void {
  languages.registerCompletionItemProvider(LSP_LANGUAGES, {
    triggerCharacters: COMPLETION_TRIGGERS,
    provideCompletionItems,
  })
  languages.registerHoverProvider(LSP_LANGUAGES, { provideHover })
  languages.registerSignatureHelpProvider(LSP_LANGUAGES, {
    signatureHelpTriggerCharacters: SIGNATURE_TRIGGERS,
    signatureHelpRetriggerCharacters: SIGNATURE_RETRIGGERS,
    provideSignatureHelp,
  })
  languages.registerDefinitionProvider(LSP_LANGUAGES, { provideDefinition })
  languages.registerReferenceProvider(LSP_LANGUAGES, { provideReferences })
  languages.registerDocumentSymbolProvider(LSP_LANGUAGES, { provideDocumentSymbols })
}

function registerEditingProviders(): void {
  languages.registerRenameProvider(LSP_LANGUAGES, { provideRenameEdits })
  languages.registerCodeActionProvider(LSP_LANGUAGES, { provideCodeActions })
  languages.registerCodeLensProvider(LSP_LANGUAGES, { provideCodeLenses, resolveCodeLens })
  languages.registerDocumentSemanticTokensProvider(LSP_LANGUAGES, lspDocumentSemanticTokensProvider)
  languages.registerDocumentFormattingEditProvider(LSP_LANGUAGES, {
    provideDocumentFormattingEdits,
  })
}

class ProviderRegistration {
  private registered = false

  once(register: () => void): void {
    if (this.registered) return
    this.registered = true
    register()
  }
}

const registration = new ProviderRegistration()

function registerAll(): void {
  registerEditorHooks()
  registerNavigationProviders()
  registerEditingProviders()
}

export function registerLspProviders(): void {
  registration.once(registerAll)
}
