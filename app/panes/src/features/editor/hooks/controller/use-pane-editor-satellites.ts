import { useEffect, useState } from 'react'
import { KeyCode, KeyMod } from 'monaco-editor/esm/vs/editor/editor.api.js'
import type * as Monaco from 'monaco-editor'
import { useStore } from 'zustand'
import type { ActiveEditorContext } from '@/features/editor/lib/active/active-editor-context'
import { documentRefOf, documentUri } from '@/features/editor/documents/registry/document-ref'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { isEditorContent } from '@/features/panes/types/content/pane-content'
import type { PaneEditorSatelliteDeps } from './pane-editor-satellite-deps'
import {
  useEditorOptions,
  useEditorTheme,
  useModelOptions,
} from '../appearance/use-editor-appearance'

type StandaloneEditor = Monaco.editor.IStandaloneCodeEditor

interface BoundEditor {
  editor: StandaloneEditor | null
  model: Monaco.editor.ITextModel | null
  uri: string
  filePath: string
}

const UNBOUND: BoundEditor = { editor: null, model: null, uri: '', filePath: '' }

function toBound(ctx: ActiveEditorContext | undefined): BoundEditor {
  if (!ctx) return UNBOUND
  return {
    editor: (ctx.editor as StandaloneEditor | undefined) ?? null,
    model: (ctx.model as Monaco.editor.ITextModel | undefined) ?? null,
    uri: ctx.uri,
    filePath: ctx.filePath,
  }
}

export function usePaneEditorSatellites(paneId: string, deps: PaneEditorSatelliteDeps): void {
  const { registry, readOnly = false, scrollable = true, isActiveSurface = true } = deps

  const [bound, setBound] = useState<BoundEditor>(() => toBound(registry.get(paneId)))
  useEffect(() => registry.subscribe(paneId, (ctx) => setBound(toBound(ctx))), [paneId, registry])
  const { editor, model, uri, filePath } = bound

  const languageOverride = useStore(windowPaneStore, (state) => {
    const own = state.buffers.find(
      (b) => isEditorContent(b) && documentUri(documentRefOf(b)) === uri,
    )
    return own && isEditorContent(own) ? own.languageOverride : undefined
  })

  useEditorTheme(editor)
  useEditorOptions(editor, { readOnly, scrollable })
  useModelOptions(model, filePath, languageOverride)

  useSelectAllCommand(editor)
  const focusable = isActiveSurface && !readOnly
  useFocusOnActivation(focusable ? editor : null, model)
}

function selectAll(editor: StandaloneEditor): void {
  const model = editor.getModel()
  if (model) editor.setSelection(model.getFullModelRange())
}

function useSelectAllCommand(editor: StandaloneEditor | null): void {
  useEffect(() => {
    editor?.addCommand(KeyMod.CtrlCmd | KeyCode.KeyA, () => selectAll(editor))
  }, [editor])
}

function useFocusOnActivation(
  editor: StandaloneEditor | null,
  model: Monaco.editor.ITextModel | null,
): void {
  useEffect(() => {
    if (!model) return
    editor?.focus()
  }, [editor, model])
}
