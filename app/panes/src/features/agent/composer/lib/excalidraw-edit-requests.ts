import { create } from 'zustand'
import type { ParsedExcalidrawScene } from '@/features/agent/composer/plate/attachments/excalidraw-scene'

interface ExcalidrawEditRequests {
  requests: Record<string, ParsedExcalidrawScene>
}

export const useExcalidrawEditRequests = create<ExcalidrawEditRequests>(() => ({ requests: {} }))

export function requestExcalidrawEdit(chatId: string, scene: ParsedExcalidrawScene) {
  useExcalidrawEditRequests.setState((s) => ({ requests: { ...s.requests, [chatId]: scene } }))
}
