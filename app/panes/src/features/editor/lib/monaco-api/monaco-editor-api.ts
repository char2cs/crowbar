import type { IEditorLike } from '@/features/editor/lib/monaco-api/i-editor-like'

export interface MonacoEditorApi {
  create(container: HTMLElement): IEditorLike
}
