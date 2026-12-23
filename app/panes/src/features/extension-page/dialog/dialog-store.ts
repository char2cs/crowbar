import { create } from 'zustand'
import type { PaneParams } from '@/sdk/pane/pane-params'
import type { ExtensionContribution } from '@/core/entities/extension/extension-contribution'

export interface DialogRequest {
  id: string
  hostId: string
  spaceId: string
  extensionId: string
  extensionName: string
  modal: Pick<ExtensionContribution['modals'][number], 'id' | 'title' | 'entry' | 'size'>
  params: PaneParams
  row: { rowId: string; folderId?: string }
  onClose: string | null
  failed: string
}

interface DialogState {
  dialog: DialogRequest | null
  open: (dialog: DialogRequest) => void
  take: (id: string) => DialogRequest | null
}

export const useExtensionDialogStore = create<DialogState>()((set, get) => ({
  dialog: null,
  open: (dialog) => {
    if (!get().dialog) set({ dialog })
  },
  take: (id) => {
    const { dialog } = get()
    if (dialog?.id !== id) return null
    set({ dialog: null })
    return dialog
  },
}))
