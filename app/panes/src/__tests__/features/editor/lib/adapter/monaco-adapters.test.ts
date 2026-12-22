import { describe, expect, it, vi } from 'vitest'
import { documentUri } from '@/features/editor/documents/registry/document-ref'
import { workspaceRef } from '@/lib/api/document/documents'

vi.mock('monaco-editor/esm/vs/editor/editor.api.js', async () => {
  const { fakeMonacoApi } = await import('@/__tests__/__fixtures__/editor/fake-monaco-api')
  return fakeMonacoApi()
})

import { editor as monacoEditor } from 'monaco-editor/esm/vs/editor/editor.api.js'
import {
  EDITOR_CREATE_OPTIONS,
  langForUri,
  realEditorApi,
  realModelApi,
} from '@/features/editor/lib/adapter/monaco-adapters'

describe('monaco-adapters', () => {
  it.each([
    ['realModelApi', 'createModel', () => realModelApi()],
    ['realModelApi', 'getModel', () => realModelApi()],
    ['realEditorApi', 'create', () => realEditorApi(EDITOR_CREATE_OPTIONS)],
  ])('%s exposes %s as a function', (_name, member, build) => {
    expect(typeof (build() as unknown as Record<string, unknown>)[member]).toBe('function')
  })

  it.each([
    ['editContext', false],
    ['automaticLayout', false],
    ['extraEditorClassName', 'no-user-select'],
  ] as const)('EDITOR_CREATE_OPTIONS sets %s to %s', (key, expected) => {
    expect(EDITOR_CREATE_OPTIONS[key]).toBe(expected)
  })

  it('EDITOR_CREATE_OPTIONS excludes the model', () => {
    expect('model' in EDITOR_CREATE_OPTIONS).toBe(false)
  })

  it('createModel wraps the model with a string uri and dispose()', () => {
    const model = realModelApi().createModel('hello', 'typescript', 'crowbar://editor/x')
    expect(typeof model.uri).toBe('string')
    expect(typeof model.dispose).toBe('function')
  })

  it('replaceAll replaces the whole text as an undo step of its own', () => {
    const model = realModelApi().createModel('hello', 'typescript', 'crowbar://editor/x')
    const raw = vi.mocked(monacoEditor.createModel).mock.results.at(-1)?.value

    model.replaceAll('world')

    expect(model.getValue()).toBe('world')
    expect(raw.pushStackElement).toHaveBeenCalledTimes(2)
  })

  it('langForUri derives a monaco language id from the file path', () => {
    expect(langForUri(documentUri(workspaceRef('ws-1', '/proj/main.ts')))).toBe('typescript')
  })
})
