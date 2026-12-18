import { create } from 'zustand'

interface DroppedPath {
  path: string
  name: string
}

export type DraftFile = File | DroppedPath

export const useDraftFilesStore = create<Record<string, DraftFile[] | undefined>>()(() => ({}))

export function holdDraftFiles(draftId: string, files: DraftFile[]): void {
  useDraftFilesStore.setState({ [draftId]: files })
}
