import { create } from 'zustand'
import { createSelectors } from '@/lib/store/zustand-selectors'

interface ZoomActions {
  zoomIn: () => void
  zoomOut: () => void
  resetZoom: () => void
  setZoom: (z: number) => void
  setEditorZoomLevel: (z: number) => void
  setTerminalZoomLevel: (z: number) => void
}

interface ZoomState {
  zoom: number
  editorZoomLevel: number
  terminalZoomLevel: number
  actions: ZoomActions
}

const ZOOM_STEP = 0.1
const MAX_ZOOM = 3
const MIN_ZOOM = 0.3
const roundToStep = (z: number) => Math.round(z * 10) / 10

const useZoomStoreBase = create<ZoomState>((set) => ({
  zoom: 1,
  editorZoomLevel: 1,
  terminalZoomLevel: 1,
  actions: {
    zoomIn: () => set((s) => ({ zoom: Math.min(roundToStep(s.zoom + ZOOM_STEP), MAX_ZOOM) })),
    zoomOut: () => set((s) => ({ zoom: Math.max(roundToStep(s.zoom - ZOOM_STEP), MIN_ZOOM) })),
    resetZoom: () => set({ zoom: 1, editorZoomLevel: 1, terminalZoomLevel: 1 }),
    setZoom: (z) => set({ zoom: z }),
    setEditorZoomLevel: (z) => set({ editorZoomLevel: z }),
    setTerminalZoomLevel: (z) => set({ terminalZoomLevel: z }),
  },
}))

export const useZoomStore = createSelectors(useZoomStoreBase)
