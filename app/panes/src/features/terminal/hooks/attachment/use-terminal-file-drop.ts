import { useCallback, type RefObject } from 'react'
import { useFileDrop } from '@/features/file-system/file-drop'
import { formatDroppedPathsForTerminal } from '@/features/terminal/lib/input/terminal-file-drop'

export function useTerminalFileDrop(
  containerRef: RefObject<HTMLDivElement | null>,
  write: (data: string, origin: string) => void,
  focus: () => void,
) {
  const handleFileDrop = useCallback(
    (paths: string[]) => {
      const text = formatDroppedPathsForTerminal(paths)
      if (!text) return
      write(text, 'file-drop')
      focus()
    },
    [focus, write],
  )
  useFileDrop(containerRef, handleFileDrop)
}
