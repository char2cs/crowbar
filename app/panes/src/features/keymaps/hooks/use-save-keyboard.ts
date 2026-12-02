import { useEffect } from 'react'
import { APPLE_KEYBOARD } from '@/utils/platform'
import { saveActiveBuffer, saveAllDirtyBuffers } from '@/features/editor/lib/buffer-save'

function useSaveChord(shift: boolean, save: () => Promise<unknown>) {
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      const modKey = APPLE_KEYBOARD ? e.metaKey : e.ctrlKey

      if (e.defaultPrevented || !modKey || e.repeat) return
      if (e.key !== 's' && e.key !== 'S') return
      if (e.altKey || e.shiftKey !== shift) return

      e.preventDefault()
      void save()
    }

    window.addEventListener('keydown', handleKeyDown)
    return () => window.removeEventListener('keydown', handleKeyDown)
  }, [shift, save])
}

export function useSaveKeyboard() {
  useSaveChord(false, saveActiveBuffer)
}

export function useSaveAllKeyboard() {
  useSaveChord(true, saveAllDirtyBuffers)
}
