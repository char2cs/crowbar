import { editor as monacoEditor, Uri } from 'monaco-editor/esm/vs/editor/editor.api.js'
import '@/features/editor/monaco/language/language-contributions'
import type { IEditorLike } from '@/features/editor/lib/adapter/i-editor-like'
import type { MonacoEditorApi } from '@/features/editor/lib/adapter/monaco-editor-api'
import type { IModelLike } from '@/features/editor/documents/model/i-model-like'
import type { MonacoModelApi } from '@/features/editor/documents/model/monaco-model-api'
import { refFromUri } from '@/features/editor/documents/registry/document-ref'
import { getLanguageIdFromPath } from '@/features/editor/lib/grammar/language-id'
import { toMonacoLanguageId } from '@/features/editor/monaco/language/language'

export const EDITOR_CREATE_OPTIONS: monacoEditor.IStandaloneEditorConstructionOptions = {
  automaticLayout: false,
  editContext: false,
  extraEditorClassName: 'no-user-select',
  insertSpaces: true,
  detectIndentation: false,
  lineDecorationsWidth: 0,
  minimap: { enabled: false },
  scrollBeyondLastLine: false,
  occurrencesHighlight: 'off',
  selectionHighlight: true,
  quickSuggestions: true,
  suggestOnTriggerCharacters: true,
  parameterHints: { enabled: true },
  cursorStyle: 'line',
  cursorBlinking: 'blink',
  contextmenu: false,
  overviewRulerLanes: 0,
  fixedOverflowWidgets: true,
  scrollbar: {
    vertical: 'auto',
    horizontal: 'auto',
  },
}

export function langForUri(uri: string): string {
  return toMonacoLanguageId(getLanguageIdFromPath(refFromUri(uri)?.path ?? ''))
}

class ModelAdapter implements IModelLike {
  constructor(private readonly model: monacoEditor.ITextModel) {}

  get uri(): string {
    return this.model.uri.toString()
  }

  dispose(): void {
    this.model.dispose()
  }

  getValue(): string {
    return this.model.getValue()
  }

  getValueLength(): number {
    return this.model.getValueLength()
  }

  getAlternativeVersionId(): number {
    return this.model.getAlternativeVersionId()
  }

  onDidChangeContent(listener: () => void): { dispose(): void } {
    return this.model.onDidChangeContent(() => listener())
  }

  replaceAll(text: string): void {
    this.rewrite(text)
  }

  replaceAllKeepingSelections(text: string): void {
    const showing = monacoEditor.getEditors().filter((e) => e.getModel() === this.model)
    const carets = showing.map((e) => e.getSelections())
    this.rewrite(text)
    showing.forEach((e, i) => this.restoreCaret(e, carets[i]))
  }

  private restoreCaret(
    editor: monacoEditor.ICodeEditor,
    selections: ReturnType<monacoEditor.ICodeEditor['getSelections']>,
  ) {
    if (selections) editor.setSelections(selections)
  }

  private rewrite(text: string): void {
    this.model.pushStackElement()
    this.model.pushEditOperations(
      null,
      [{ range: this.model.getFullModelRange(), text }],
      () => null,
    )
    this.model.pushStackElement()
  }
}

class EditorAdapter implements IEditorLike {
  constructor(private readonly editor: monacoEditor.IStandaloneCodeEditor) {}

  setModel(model: IModelLike | null): void {
    this.editor.setModel(model ? monacoEditor.getModel(Uri.parse(model.uri)) : null)
  }

  getModel(): IModelLike | null {
    const model = this.editor.getModel()
    return model ? new ModelAdapter(model) : null
  }

  saveViewState(): unknown {
    return this.editor.saveViewState()
  }

  restoreViewState(state: unknown): void {
    this.editor.restoreViewState(state as monacoEditor.ICodeEditorViewState | null)
  }

  layout(): void {
    this.editor.layout()
  }

  dispose(): void {
    this.editor.dispose()
  }

  raw(): unknown {
    return this.editor
  }
}

class RealModelApi implements MonacoModelApi {
  createModel(value: string, languageId: string, uri: string): IModelLike {
    return new ModelAdapter(monacoEditor.createModel(value, languageId, Uri.parse(uri)))
  }

  getModel(uri: string): IModelLike | null {
    const model = monacoEditor.getModel(Uri.parse(uri))
    return model ? new ModelAdapter(model) : null
  }
}

class RealEditorApi implements MonacoEditorApi {
  constructor(private readonly options: monacoEditor.IStandaloneEditorConstructionOptions) {}

  create(container: HTMLElement): IEditorLike {
    return new EditorAdapter(monacoEditor.create(container, { ...this.options }))
  }
}

export function realModelApi(): MonacoModelApi {
  return new RealModelApi()
}

export function realEditorApi(
  options: monacoEditor.IStandaloneEditorConstructionOptions,
): MonacoEditorApi {
  return new RealEditorApi(options)
}
