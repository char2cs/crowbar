import type { Dispatch, ReactNode } from 'react'
import { dialogQueue } from '@/components/ui/primitive-dialog/dialog-queue'
import type { DialogRequest } from '@/components/ui/primitive-dialog/dialog-request'
import {
  hasNativeChrome,
  nativeConfirm,
} from '@/features/window/native-chrome/native-chrome-bridge'

const CONFIRM_LABEL = 'Confirm'
const CANCEL_LABEL = 'Cancel'

interface DialogLabels {
  title?: string
  confirmLabel?: string
  cancelLabel?: string
}

interface ConfirmOptions extends DialogLabels {
  destructive?: boolean
}

interface PromptOptions extends DialogLabels {
  defaultValue?: string
  placeholder?: string
}

function confirmLabels(options: ConfirmOptions) {
  return {
    title: options.title ?? CONFIRM_LABEL,
    confirmLabel: options.confirmLabel ?? CONFIRM_LABEL,
    cancelLabel: options.cancelLabel ?? CANCEL_LABEL,
    destructive: options.destructive ?? false,
  }
}

function confirmRequest(
  message: ReactNode,
  options: ConfirmOptions,
  resolve: Dispatch<boolean>,
): DialogRequest {
  return {
    id: dialogQueue.requestId(),
    kind: 'confirm',
    message,
    ...confirmLabels(options),
    onConfirm: () => resolve(true),
    onDismiss: () => resolve(false),
  }
}

function promptRequest(
  message: ReactNode,
  options: PromptOptions,
  resolve: Dispatch<string | null>,
): DialogRequest {
  return {
    id: dialogQueue.requestId(),
    kind: 'prompt',
    title: options.title ?? 'Input',
    message,
    defaultValue: options.defaultValue ?? '',
    placeholder: options.placeholder,
    confirmLabel: options.confirmLabel ?? 'OK',
    cancelLabel: options.cancelLabel ?? CANCEL_LABEL,
    onConfirm: (value) => resolve(value),
    onDismiss: () => resolve(null),
  }
}

export function primitiveConfirm(
  message: ReactNode,
  options: ConfirmOptions = {},
): Promise<boolean> {
  if (hasNativeChrome() && typeof message === 'string') {
    return nativeConfirm({ message, ...confirmLabels(options) })
  }

  return new Promise((resolve) => dialogQueue.enqueue(confirmRequest(message, options, resolve)))
}

export function primitivePrompt(
  message: ReactNode,
  options: PromptOptions = {},
): Promise<string | null> {
  return new Promise((resolve) => dialogQueue.enqueue(promptRequest(message, options, resolve)))
}
