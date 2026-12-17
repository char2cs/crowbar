import type { IEditorLike } from '@/features/editor/lib/i-editor-like'

export interface MonacoEditorApi {
  create(container: HTMLElement): IEditorLike
}
