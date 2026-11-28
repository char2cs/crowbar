import { create } from 'zustand'

export const useDraftFilesStore = create<Record<string, File[] | undefined>>()(() => ({}))

export function holdDraftFiles(draftId: string, files: File[]): void {
  useDraftFilesStore.setState({ [draftId]: files })
}
