import type { PaneParams } from './pane-params'
import type { OpenTarget } from './open-target'
import type { ViewedFile } from './viewed-file'
import type { ModalResult } from './modal-result'
import type { PaneToast } from './pane-toast'

export type PaneFrame =
  | { kind: 'pane.register'; typeId: string; sdkVersion: string }
  | ({ kind: 'pane.open'; typeId: string; params: PaneParams; url?: string } & Partial<OpenTarget>)
  | { kind: 'pane.setTitle'; title: string }
  | { kind: 'pane.setParams'; params: PaneParams }
  | { kind: 'pane.setState'; state: unknown }
  | { kind: 'pane.setDirty'; dirty: boolean }
  | { kind: 'pane.setHeight'; height: number }
  | { kind: 'pane.openRefused'; title?: string; message: string }
  | { kind: 'request'; id: number; method: string; params: unknown }
  | { kind: 'subscribe'; id: number; event: string }
  | { kind: 'unsubscribe'; id: number }
  | { kind: 'command.run'; command: string }
  | { kind: 'shell.openExternal'; url: string }
  | { kind: 'shell.reveal'; path: string }
  | { kind: 'settings.set'; version: number; key: string; value: unknown }
  | { kind: 'review.setViewed'; files: ViewedFile[]; viewed: boolean }
  | { kind: 'document.edit'; text: string }
  | { kind: 'document.showSource' }
  | { kind: 'document.save' }
  | ({ kind: 'shell.toast' } & PaneToast)
  | { kind: 'shell.toastClose'; key: string }
  | { kind: 'modal.close'; result?: ModalResult }
  | { kind: 'modal.setBusy'; busy: boolean }
  | { kind: 'modal.setTitle'; title: string }
  | { kind: 'modal.onDismissRequest' }
  | { kind: 'modal.dismissAnswer'; close: boolean }
  | { kind: 'panel.context' }
  | {
      kind: 'slot.action'
      extensionId: string
      action: string
      params: Record<string, string>
    }
  | { kind: 'slot.new-thread.footer.retry' }
