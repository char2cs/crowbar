import type { IModelLike } from '@/features/editor/documents/i-model-like'

export interface IEditorLike {
  setModel(model: IModelLike | null): void
  getModel(): IModelLike | null
  saveViewState(): unknown
  restoreViewState(state: unknown): void
  layout(): void
  dispose(): void
  raw(): unknown
}
