import type { IEditorLike } from '@/features/editor/lib/adapter/i-editor-like'

export interface MonacoEditorApi {
  create(container: HTMLElement): IEditorLike
}
