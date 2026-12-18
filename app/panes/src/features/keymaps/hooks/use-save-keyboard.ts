import { useEffect } from 'react'
import { APPLE_KEYBOARD } from '@/lib/bridge/platform'
import { saveActiveBuffer, saveAllDirtyBuffers } from '@/features/editor/lib/buffer/buffer-save'

interface SaveBinding {
  shift: boolean
  save: () => Promise<unknown>
}

const SAVE_ACTIVE: SaveBinding = { shift: false, save: saveActiveBuffer }
const SAVE_ALL: SaveBinding = { shift: true, save: saveAllDirtyBuffers }

function isSaveEvent(e: KeyboardEvent, binding: SaveBinding): boolean {
  const modKey = APPLE_KEYBOARD ? e.metaKey : e.ctrlKey
  const ignored = e.defaultPrevented || !modKey || e.repeat
  if (ignored) return false
  if (e.key !== 's' && e.key !== 'S') return false
  return !e.altKey && e.shiftKey === binding.shift
}

function listenForSave(binding: SaveBinding): () => void {
  const handleKeyDown = (e: KeyboardEvent) => {
    if (!isSaveEvent(e, binding)) return
    e.preventDefault()
    void binding.save()
  }
  window.addEventListener('keydown', handleKeyDown)
  return () => window.removeEventListener('keydown', handleKeyDown)
}

function useSaveChord(binding: SaveBinding) {
  useEffect(() => listenForSave(binding), [binding])
}

export function useSaveKeyboard() {
  useSaveChord(SAVE_ACTIVE)
}

export function useSaveAllKeyboard() {
  useSaveChord(SAVE_ALL)
}
