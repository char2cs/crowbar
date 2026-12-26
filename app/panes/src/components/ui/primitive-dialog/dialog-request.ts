import type { ReactNode } from 'react'

type DialogRequestBase = { id: number; title: string; message: ReactNode }

type ConfirmRequest = {
  kind: 'confirm'
  confirmLabel: string
  cancelLabel: string
  destructive: boolean
  onConfirm(): void
  onDismiss(): void
}

type PromptRequest = {
  kind: 'prompt'
  confirmLabel: string
  cancelLabel: string
  defaultValue: string
  placeholder?: string
  onConfirm(value: string): void
  onDismiss(): void
}

export type DialogRequest = DialogRequestBase & (ConfirmRequest | PromptRequest)
