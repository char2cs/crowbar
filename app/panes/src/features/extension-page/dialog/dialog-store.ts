import { create } from 'zustand'
import type { DialogRequest } from '@/features/extension-page/dialog/dialog-request'

interface DialogState {
  dialog: DialogRequest | null
  open: (dialog: DialogRequest) => boolean
  take: (id: string) => DialogRequest | null
}

export const useExtensionDialogStore = create<DialogState>()((set, get) => ({
  dialog: null,
  open: (dialog) => {
    if (get().dialog) return false
    set({ dialog })
    return true
  },
  take: (id) => {
    const { dialog } = get()
    if (dialog?.id !== id) return null
    set({ dialog: null })
    return dialog
  },
}))
