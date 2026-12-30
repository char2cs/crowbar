import type { Dispatch } from 'react'
import { askShell, shellDraws } from '@/lib/shell/sheet/shell-sheets'
import type { WishEntry } from '@/sdk/wish/part/wish-entry'
import { dialogQueue } from '@/components/ui/primitive-dialog/dialog-queue'
import type { DialogRequest } from '@/components/ui/primitive-dialog/dialog-request'

const CONFIRM_LABEL = 'Confirm'
const CANCEL_LABEL = 'Cancel'
const CONFIRM = 'confirm'
const NAME = 'name'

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
  message: string,
  options: ConfirmOptions,
  resolve: Dispatch<boolean>,
): DialogRequest {
  return {
    id: dialogQueue.requestId(),
    kind: CONFIRM,
    message,
    ...confirmLabels(options),
    onConfirm: () => resolve(true),
    onDismiss: () => resolve(false),
  }
}

function promptLabels(options: PromptOptions) {
  return {
    title: options.title ?? 'Input',
    confirmLabel: options.confirmLabel ?? 'OK',
    cancelLabel: options.cancelLabel ?? CANCEL_LABEL,
  }
}

function promptRequest(
  message: string,
  options: PromptOptions,
  resolve: Dispatch<string | null>,
): DialogRequest {
  return {
    id: dialogQueue.requestId(),
    kind: 'prompt',
    message,
    ...promptLabels(options),
    defaultValue: options.defaultValue ?? '',
    placeholder: options.placeholder,
    onConfirm: (value) => resolve(value),
    onDismiss: () => resolve(null),
  }
}

function buttonsOf(
  labels: { confirmLabel: string; cancelLabel: string },
  role: WishEntry['role'],
): { accept: WishEntry; cancel: WishEntry } {
  const { confirmLabel, cancelLabel } = labels
  return {
    accept: { id: 'accept', title: confirmLabel, role, enabled: true },
    cancel: { id: 'cancel', title: cancelLabel, role: 'cancel', enabled: true },
  }
}

async function askConfirm(message: string, options: ConfirmOptions): Promise<boolean> {
  const labels = confirmLabels(options)
  const buttons = buttonsOf(labels, labels.destructive ? 'dangerous' : 'main')
  const answer = await askShell({ kind: CONFIRM, title: labels.title, message, ...buttons })
  return answer.kind === 'confirmed'
}

async function askName(message: string, options: PromptOptions): Promise<string | null> {
  const labels = promptLabels(options)
  const answer = await askShell({
    kind: NAME,
    title: labels.title,
    message,
    placeholder: options.placeholder,
    text: options.defaultValue ?? '',
    ...buttonsOf(labels, 'main'),
  })
  return answer.kind === NAME ? answer.text : null
}

export function primitiveConfirm(message: string, options: ConfirmOptions = {}): Promise<boolean> {
  if (shellDraws(CONFIRM)) return askConfirm(message, options)
  return new Promise((resolve) => dialogQueue.enqueue(confirmRequest(message, options, resolve)))
}

export function primitivePrompt(
  message: string,
  options: PromptOptions = {},
): Promise<string | null> {
  if (shellDraws(NAME)) return askName(message, options)
  return new Promise((resolve) => dialogQueue.enqueue(promptRequest(message, options, resolve)))
}
