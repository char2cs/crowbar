import { documentUri } from '@/features/editor/documents/registry/document-ref'
import type { ActiveEditorContext } from '@/features/editor/lib/active/active-editor-context'
import type { ActiveEditorRegistry } from '@/features/editor/lib/active/active-editor-registry'
import type { ActiveBufferInfo } from '@/features/editor/lib/active/active-buffer-info'
import type { PaneSwitchManager } from '@/features/editor/lib/pane/pane-switch-manager'

interface EditorWithModel {
  getModel(): unknown
}

export function applyActiveBuffer(
  deps: { manager: PaneSwitchManager; registry: ActiveEditorRegistry },
  paneId: string,
  buffer: ActiveBufferInfo | null,
): ActiveEditorContext | undefined {
  if (!buffer) return undefined
  const { manager, registry } = deps
  const uri = documentUri(buffer.doc)

  if (!manager.showBuffer(paneId, uri)) return undefined

  const editor = manager.getRawEditor(paneId) as EditorWithModel | null
  const model = editor?.getModel() ?? null
  if (!editor || !model) return undefined

  const ctx: ActiveEditorContext = {
    paneId,
    uri,
    filePath: buffer.doc.path,
    model,
    editor,
  }
  registry.set(paneId, ctx)
  return ctx
}
