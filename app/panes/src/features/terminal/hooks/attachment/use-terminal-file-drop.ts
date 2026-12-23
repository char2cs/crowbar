import { useCallback, type RefObject } from 'react'
import { useTauriFileDrop } from '@/features/file-system/tauri-file-drop'
import { formatDroppedPathsForTerminal } from '@/features/terminal/lib/input/terminal-file-drop'

export function useTerminalFileDrop(
  containerRef: RefObject<HTMLDivElement | null>,
  write: (data: string, origin: string) => void,
  focus: () => void,
) {
  const handleTauriDrop = useCallback(
    (paths: string[]) => {
      const text = formatDroppedPathsForTerminal(paths)
      if (!text) return
      write(text, 'file-drop')
      focus()
    },
    [focus, write],
  )
  useTauriFileDrop(containerRef, handleTauriDrop)
}
