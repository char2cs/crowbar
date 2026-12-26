import { useStore } from 'zustand'
import { useShallow } from 'zustand/react/shallow'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { WindowPaneState } from '@/features/panes/stores/window-pane-state'
import type { BufferActions } from '@/features/panes/stores/slices/buffer-actions'
import type { PaneContent } from '@/features/panes/types/content/pane-content'

function useBufferStore<T>(selector: (state: WindowPaneState) => T): T {
  return useStore(windowPaneStore, selector)
}

export const useBufferActions = (): BufferActions => useBufferStore((s) => s.bufferActions)

export const useBufferById = (id: string): PaneContent | undefined =>
  useBufferStore((s) => s.buffers.find((b) => b.id === id))

export const useBuffersByIds = (ids: string[]): PaneContent[] =>
  useBufferStore(
    useShallow((s) => {
      const map = new Map(s.buffers.map((b) => [b.id, b]))
      return ids.flatMap((id) => {
        const buffer = map.get(id)
        return buffer ? [buffer] : []
      })
    }),
  )

export const useTerminalBufferCount = (): number =>
  useBufferStore((s) => s.buffers.filter((b) => b.type === 'terminal').length)
