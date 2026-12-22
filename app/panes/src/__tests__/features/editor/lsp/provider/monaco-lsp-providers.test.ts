import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type * as Monaco from 'monaco-editor'

const monaco = vi.hoisted(() => {
  const commands = new Map<string, (...args: unknown[]) => void>()
  const providers = new Map<string, Record<string, (...args: never[]) => unknown>>()
  const models = new Map<string, { pushEditOperations: ReturnType<typeof vi.fn> }>()
  const register = (kind: string) => (_selector: unknown, provider: never) => {
    providers.set(kind, provider)
    return { dispose() {} }
  }
  const registerCommand = (id: string, handler: (...args: unknown[]) => void) => {
    commands.set(id, handler)
  }
  const getModel = (uri: { toString(): string }) => {
    const model = models.get(uri.toString())
    return model ? { ...model, uri, pushStackElement() {} } : null
  }
  const registrations = {
    registerCompletionItemProvider: register('completion'),
    registerHoverProvider: register('hover'),
    registerSignatureHelpProvider: register('signatureHelp'),
    registerDefinitionProvider: register('definition'),
    registerReferenceProvider: register('references'),
    registerRenameProvider: register('rename'),
    registerCodeActionProvider: register('codeAction'),
    registerDocumentSymbolProvider: register('documentSymbol'),
    registerCodeLensProvider: register('codeLens'),
    registerDocumentSemanticTokensProvider: register('semanticTokens'),
    registerDocumentFormattingEditProvider: register('formatting'),
  }
  return { commands, providers, models, registerCommand, getModel, registrations }
})

vi.mock('monaco-editor/esm/vs/editor/editor.api.js', () => ({
  Uri: { parse: (value: string) => ({ toString: () => value }) },
  editor: {
    registerCommand: monaco.registerCommand,
    registerEditorOpener: () => ({ dispose() {} }),
    getModel: monaco.getModel,
    getEditors: () => [],
  },
  languages: {
    getLanguages: () => [],
    register: () => {},
    setMonarchTokensProvider: () => {},
    registerDocumentRangeSemanticTokensProvider: () => {},
    CodeActionTriggerType: { Invoke: 1, Auto: 2 },
    ...monaco.registrations,
  },
}))
vi.mock('@/features/editor/lsp/client/lsp-query', () => ({ query: vi.fn() }))
vi.mock('@/features/editor/lsp/client/lsp-client', () => {
  const request = vi.fn()
  return { LspClient: { getInstance: () => ({ request }) } }
})

import { documentUri } from '@/features/editor/documents/registry/document-ref'
import { LspClient } from '@/features/editor/lsp/client/lsp-client'
import { query } from '@/features/editor/lsp/client/lsp-query'
import { registerLspProviders } from '@/features/editor/lsp/provider/monaco-lsp-providers'
import { workspaceRef } from '@/lib/api/document/documents'
import {
  expectMigratingShown,
  expectReported,
  migratingRefusal,
  refusal,
  watchToasts,
} from '@/__tests__/__fixtures__/daemon/reports'
import { proxyMarkerError } from '@/lib/api/errors'
import { destroyHostRuntime } from '@/features/hosts/stores/host-runtime-registry'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'

registerLspProviders()

const target = { wsId: 'ws1', path: 'main.go' }
const model = {} as Monaco.editor.ITextModel
const none = {} as Monaco.CancellationToken
const request = vi.mocked(LspClient.getInstance().request)
const range = { start: { line: 0, character: 0 }, end: { line: 0, character: 0 } }

function provider(kind: string) {
  const found = monaco.providers.get(kind)
  if (!found) throw new Error(`${kind} provider not registered`)
  return found as Record<string, (...args: unknown[]) => Promise<unknown>>
}

async function run(command: Monaco.languages.Command | undefined) {
  const handler = monaco.commands.get(command?.id ?? '')
  if (!handler) throw new Error(`no command ${command?.id}`)
  handler(undefined, ...(command?.arguments ?? []))
  await vi.waitFor(() => expect(request).toHaveBeenCalled())
}

describe('LSP commands', () => {
  beforeEach(() => {
    vi.mocked(query).mockReset()
    request.mockReset()
    monaco.models.clear()
  })

  it('makes a server lens runnable and keeps a client-only lens a label', async () => {
    vi.mocked(query).mockResolvedValue({
      target,
      result: [
        { range, command: { title: 'run test', command: 'gopls.test', arguments: [1] } },
        { range, command: { title: '3 references', command: '' } },
      ],
    })

    const { lenses } = (await provider('codeLens').provideCodeLenses(model, none)) as {
      lenses: Monaco.languages.CodeLens[]
    }

    expect(lenses[0].command).toMatchObject({ title: 'run test', id: 'crowbar.lsp.runCommand' })
    expect(lenses[1].command).toEqual({ id: '', title: '3 references' })

    const goMod = { pushEditOperations: vi.fn() }
    monaco.models.set(documentUri(workspaceRef('ws1', 'go.mod')), goMod)
    request.mockResolvedValue({
      result: null,
      edits: [{ changes: { 'go.mod': [{ range, newText: 'require x\n' }] } }],
    })
    await run(lenses[0].command)

    expect(request).toHaveBeenCalledWith('ws1', 'executeCommand', {
      path: 'main.go',
      command: 'gopls.test',
      arguments: [1],
    })
    await vi.waitFor(() =>
      expect(goMod.pushEditOperations).toHaveBeenCalledWith(
        [],
        [expect.objectContaining({ text: 'require x\n' })],
        expect.any(Function),
      ),
    )
  })

  it('runs a command-only code action through the daemon', async () => {
    vi.mocked(query).mockResolvedValue({
      target,
      result: [{ title: 'Tidy', command: 'gopls.tidy', arguments: [] }],
    })

    const { actions } = (await provider('codeAction').provideCodeActions(
      model,
      {},
      { markers: [], trigger: 1 },
      none,
    )) as { actions: Monaco.languages.CodeAction[] }

    expect(actions).toHaveLength(1)
    request.mockResolvedValue({ result: null, edits: [] })
    await run(actions[0].command)
    expect(request).toHaveBeenCalledWith('ws1', 'executeCommand', {
      path: 'main.go',
      command: 'gopls.tidy',
      arguments: [],
    })
  })

  it('applies the edits a command made in the order the server made them', async () => {
    vi.mocked(query).mockResolvedValue({
      target,
      result: [{ title: 'Fill', command: 'gopls.fill', arguments: [] }],
    })
    const { actions } = (await provider('codeAction').provideCodeActions(
      model,
      {},
      { markers: [], trigger: 1 },
      none,
    )) as { actions: Monaco.languages.CodeAction[] }
    const fill = { pushEditOperations: vi.fn() }
    monaco.models.set(documentUri(workspaceRef('ws1', 'fill.go')), fill)
    const at = (character: number) => ({
      start: { line: 0, character },
      end: { line: 0, character },
    })
    request.mockResolvedValue({
      result: null,
      edits: [
        { changes: { 'fill.go': [{ range: at(0), newText: 'x' }] } },
        { changes: { 'fill.go': [{ range: at(1), newText: 'y' }] } },
      ],
    })

    await run(actions[0].command)

    await vi.waitFor(() => expect(fill.pushEditOperations).toHaveBeenCalledTimes(2))
    const texts = fill.pushEditOperations.mock.calls.map(([, ops]) => ops[0].text)
    expect(texts).toEqual(['x', 'y'])
  })

  it.each([
    [
      'a refused command reports the daemon’s reason',
      () => refusal('gopls exited', 'failed_dependency'),
      (toasts: ReturnType<typeof watchToasts>) =>
        expectReported(toasts, 'Command failed', 'gopls exited'),
    ],
    [
      'a command refused while the daemon migrates shows the migrating state, not a toast',
      () => migratingRefusal(),
      (toasts: ReturnType<typeof watchToasts>) => expectMigratingShown(toasts),
    ],
  ])('%s', async (_name, rejection, expectSurfaced) => {
    const toasts = watchToasts()
    request.mockRejectedValue(rejection())
    await run({ id: 'crowbar.lsp.runCommand', title: 'x', arguments: ['ws1', 'main.go', null, {}] })
    await vi.waitFor(() => expectSurfaced(toasts))
  })
})

describe('a failed LSP command on a remote host', () => {
  afterEach(() => {
    destroyHostRuntime('h1')
    resetHostWorld()
  })

  it('is reported naming the host', async () => {
    const toasts = watchToasts()
    pairRemoteHost('h1', 'Studio Mac')
    request.mockReset().mockRejectedValue(proxyMarkerError('host-unreachable', 'h1'))
    await run({ id: 'crowbar.lsp.runCommand', title: 'x', arguments: ['ws1', 'main.go', null, {}] })
    await vi.waitFor(() => expectReported(toasts, 'Command failed', 'Couldn’t reach Studio Mac'))
  })
})
