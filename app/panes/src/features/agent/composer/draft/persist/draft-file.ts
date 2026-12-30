import { create } from 'zustand'

interface DroppedPath {
  path: string
  name: string
  size?: number
}

export type DraftFile = File | DroppedPath

export const useDraftFilesStore = create<Record<string, DraftFile[] | undefined>>()(() => ({}))

export function holdDraftFiles(draftId: string, files: DraftFile[]): void {
  useDraftFilesStore.setState({ [draftId]: files })
}

export function moveDraftFiles(from: string, to: string): void {
  const { [from]: moved, [to]: held = [] } = useDraftFilesStore.getState()
  if (!moved) return
  useDraftFilesStore.setState({ [to]: [...held, ...moved], [from]: undefined })
}
