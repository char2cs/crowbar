import type { IModelLike } from '@/features/editor/documents/model/i-model-like'

export interface MonacoModelApi {
  createModel(value: string, languageId: string, uri: string): IModelLike
  getModel(uri: string): IModelLike | null
}
