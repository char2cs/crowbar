import { vi } from 'vitest'

export class FakeUri {
  constructor(public value: string) {}
  static parse(v: string) {
    return new FakeUri(v)
  }
  toString() {
    return this.value
  }
}

function fakeModel(value: string) {
  let text = value
  const replaceText = (_s: unknown, edits: Array<{ text: string }>) => {
    text = edits[0].text
    return null
  }
  return {
    uri: FakeUri.parse('crowbar://editor/x'),
    dispose: vi.fn(),
    getValue: vi.fn(() => text),
    getFullModelRange: vi.fn(() => ({})),
    pushStackElement: vi.fn(),
    pushEditOperations: vi.fn(replaceText),
  }
}

function fakeEditor() {
  return {
    setModel: vi.fn(),
    getModel: vi.fn(() => null),
    saveViewState: vi.fn(),
    restoreViewState: vi.fn(),
    layout: vi.fn(),
    dispose: vi.fn(),
  }
}

function fakeEditorNamespace() {
  return {
    createModel: vi.fn(fakeModel),
    getModel: vi.fn(() => null),
    getEditors: vi.fn(() => []),
    create: vi.fn(fakeEditor),
  }
}

function fakeLanguagesNamespace() {
  return {
    getLanguages: vi.fn(() => []),
    register: vi.fn(),
    setMonarchTokensProvider: vi.fn(),
    registerDocumentRangeSemanticTokensProvider: vi.fn(),
  }
}

export function fakeMonacoApi() {
  return { Uri: FakeUri, editor: fakeEditorNamespace(), languages: fakeLanguagesNamespace() }
}
